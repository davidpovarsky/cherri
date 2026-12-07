package main

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"reflect"
	"testing"
)

func TestAppleNotesFactoryIdentity(t *testing.T) {
	var registry = schema.DefaultRegistry()
	for _, spec := range appleNotesTestSpecs {
		t.Run(spec.name, func(t *testing.T) {
			fresh := newAppleNotesWorkflowAction(spec.intent)
			canonical, found := registry.LookupAction(spec.name)
			if !found || !fresh.builtin || fresh.builtin != canonical.Builtin || canonical.Custom || fresh.overrideIdentifier != canonical.AppleIdentifier || !reflect.DeepEqual(fresh.platformVersions, canonical.PlatformVersions) {
				t.Fatal("cold factory and canonical identity differ")
			}
		})
	}
}
