package convert

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

// Exercise every source slot through the writer. Distinct values expose a
// swapped parameter even when both slots accept the same type.
func TestOriginalSlotProjection(t *testing.T) {
	catalog := schema.DefaultOneCatalog()
	for name, slots := range originalSlots {
		t.Run(name, func(t *testing.T) {
			view, ok := catalog.Lookup(name)
			if !ok {
				t.Fatal(name)
			}
			args := []string{}
			seen := map[int]bool{}
			for i, slot := range slots {
				args = append(args, quote(string(rune('A'+i))))
				draft, err := Write("original.cherri", name+"("+strings.Join(args, ",")+")", edition.Original, nil)
				if slot < 0 {
					if err == nil || !strings.Contains(err.Error(), "no matching 3.0 parameter") {
						t.Fatal(err, draft.Text)
					}
					continue
				}
				if err != nil || seen[slot] {
					t.Fatal(slot, err)
				}
				seen[slot] = true
				expected := view.Labels[slot] + ": " + args[i]
				if slot == view.Primary {
					expected = view.Name + "(" + args[i]
				}
				if !strings.Contains(draft.Text, expected) {
					t.Fatal(expected, draft.Text)
				}
			}
			if len(seen) != len(view.Labels) {
				t.Fatal("missing target slot", seen)
			}
		})
	}
}

func TestSetterOperationDoesNotConsumeAnAssignment(t *testing.T) {
	for _, name := range []string{"editEvent", "editReminder"} {
		for _, ed := range []edition.ID{edition.Original, edition.Legacy} {
			for _, args := range []string{`"remove"`, `"Remove","Set"`, `"x","Remove"`} {
				d, err := Write("sample.cherri", name+`("e","Title",`+args+")", ed, nil)
				if err != nil || strings.Contains(d.Text, "newValue:") != strings.Contains(args, ",") || !strings.Contains(d.Text, "mode:") {
					t.Fatal(ed, args, d.Text, err)
				}
			}
		}
	}
}

func TestTravelOrderIsDialectSpecific(t *testing.T) {
	for _, tc := range []struct {
		ed   edition.ID
		code string
	}{
		{edition.Original, `getTravelTime("Walking","work","home",false,true)`},
		{edition.Legacy, `getTravelTime("work","home","Walking",true,false)`},
		{edition.V2, `getTravelTime("work", customLocation:"home", mode:"Walking", avoidHighways:true, avoidTolls:false)`},
	} {
		d, err := Write("travel.cherri", tc.code, tc.ed, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`getTravelTime("work"`, `customLocation: "home"`, `mode: "Walking"`, `avoidHighways: true`, `avoidTolls: false`} {
			if !strings.Contains(d.Text, want) {
				t.Fatal(tc.ed, want, d.Text)
			}
		}
	}
}

func TestDropboxPickerFixedDefault(t *testing.T) {
	for _, tc := range []struct {
		ed         edition.ID
		code, flag string
	}{
		{edition.Original, `getDropboxFile("a",false)`, "false"},
		{edition.Original, `getDropboxFile("a",false,true)`, "true"},
		{edition.Legacy, `getDropboxFile(true,false,"a")`, "true"},
	} {
		d, err := Write("sample.cherri", tc.code, tc.ed, nil)
		if err != nil || !strings.Contains(d.Text, `getDropboxFile("a"`) || strings.Count(d.Text, "showDocumentPicker:") != 1 || !strings.Contains(d.Text, "showDocumentPicker: "+tc.flag) {
			t.Fatal(err, d.Text)
		}
	}
}

// Every source slot must be either explicitly unsupported or map to a
// distinct target that the One spelling resolves back to unambiguously.
func TestWholeCatalogSourceSlots(t *testing.T) {
	for _, view := range schema.DefaultOneCatalog().Actions {
		name := view.Action.CallableName
		slots, changed := originalSlots[name]
		if !changed {
			for i := range view.Action.Parameters {
				slots = append(slots, i)
			}
		}
		seen := map[int]bool{}
		for _, j := range slots {
			if j < 0 {
				continue
			}
			if j >= len(view.Labels) || seen[j] {
				t.Fatalf("%s invalid target slot %d", name, j)
			}
			seen[j] = true
			if back, ok := view.LabelAliases[view.Labels[j]]; !ok || back != j {
				t.Errorf("%s.%s maps back to %d", name, view.Labels[j], back)
			}
		}
		if len(seen) != len(view.Action.Parameters) {
			t.Errorf("%s missing target parameters", name)
		}
		for _, d := range originalDefaults[name] {
			if !seen[d.slot] || view.Action.Parameters[d.slot].TypeName != "Bool" || (d.value != "false" && d.value != "true") {
				t.Errorf("%s invalid fixed value %v", name, d)
			}
		}
	}
}
