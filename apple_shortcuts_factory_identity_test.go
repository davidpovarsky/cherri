package main

import (
	"reflect"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

// A fresh CLI process can enter V2 lowering before Legacy preParse/markBuiltins.
// Validate the factory itself against the committed canonical descriptor, so
// prior tests or catalog generation cannot hide an uninitialized identity.
func TestAppleShortcutsFactoryIdentity(t *testing.T) {
	var registry = schema.DefaultRegistry()
	for _, spec := range appleShortcutsTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			var fresh = newAppleShortcutsWorkflowAction(spec.intent)
			var canonical, found = registry.LookupAction(spec.name)
			if !found || !fresh.builtin || fresh.builtin != canonical.Builtin || canonical.Custom {
				t.Fatal("fresh Shortcuts factory differs from canonical builtin identity")
			}
			if fresh.appIdentifier+"."+fresh.identifier != canonical.AppleIdentifier ||
				fresh.nonMacOnly != canonical.NonMacOnly ||
				!reflect.DeepEqual(fresh.platformVersions, canonical.PlatformVersions) {
				t.Fatal("fresh Shortcuts identity/platform contract differs from generated schema")
			}
		})
	}
}
