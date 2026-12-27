package schema

import (
	"regexp"
	"testing"
)

func TestOneCatalog(t *testing.T) {
	registry := DefaultRegistry()
	before := registry.Fingerprint()
	catalog := NewOneCatalog(registry)
	canonical := regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)
	for _, v := range catalog.Actions {
		if !canonical.MatchString(v.Name) {
			t.Errorf("invalid canonical name %s", v.Name)
		}
		a := v.Action
		if a.CallableName == "rawAction" {
			continue
		}
		for _, name := range append([]string{v.Name}, v.Aliases...) {
			got, ok := catalog.Lookup(name)
			if !ok || got != v {
				t.Errorf("ambiguous name %s on %s", name, a.CallableName)
			}
		}
		for i, p := range a.Parameters {
			for _, label := range []string{v.Labels[i], p.Label} {
				if k, ok := v.LabelAliases[label]; !ok || k != i {
					t.Errorf("%s ambiguous label %s", v.Name, label)
				}
			}
		}
		if len(a.Parameters) > 0 && (v.Primary < 0 || v.Primary >= len(a.Parameters)) {
			t.Errorf("missing primary on %s", v.Name)
		}
	}
	for name, d := range oneOverrides {
		v, ok := registry.LookupAction(name)
		if !ok {
			t.Errorf("stale override %s", name)
			continue
		}
		view, _ := catalog.Lookup(v.CallableName)
		if d.OmitDestination != "" {
			if alt, ok := catalog.Lookup(d.OmitDestination); !ok || alt.Primary < 0 {
				t.Errorf("unknown prompt variant %s", name)
			}
		}
		for alias, target := range d.LabelAliases {
			if k, ok := view.LabelAliases[target]; !ok || view.LabelAliases[alias] != k {
				t.Errorf("%s.%s references unknown label %s", name, alias, target)
			}
		}
		for k := range d.Labels {
			if _, ok := v.ParameterByLabel(k); !ok {
				t.Errorf("%s.%s missing slot", name, k)
			}
		}
		if d.Primary != "" {
			if _, ok := v.ParameterByLabel(d.Primary); !ok {
				t.Errorf("%s missing primary %s", name, d.Primary)
			}
		}
	}
	if registry.Fingerprint() != before {
		t.Fatal("One changed the compatibility registry")
	}
}
