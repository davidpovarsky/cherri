package shortcutdebug

import (
	"testing"

	"howett.net/plist"
)

func TestCompareSimulation(t *testing.T) {
	graph := func(actions ...any) []byte {
		b, err := plist.Marshal(map[string]any{"WFWorkflowActions": actions}, plist.BinaryFormat)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	show := func(text string) any { return act("showresult", map[string]any{"Text": text}) }
	menu := func(last string) []byte {
		return graph(
			control("choosefrommenu", "g", 0, map[string]any{"WFMenuPrompt": "Choose", "WFMenuItems": []any{"A", "B"}}),
			control("choosefrommenu", "g", 1, map[string]any{"WFMenuItemTitle": "A"}), show("same"),
			control("choosefrommenu", "g", 1, map[string]any{"WFMenuItemTitle": "B"}), show(last),
			control("choosefrommenu", "g", 2, nil))
	}
	check := func(a, b []byte) SimulationComparison { return CompareSimulation(a, b, testCatalog{}, nil) }
	if r := check(menu("ok"), menu("ok")); !r.Equal || r.Runs != 3 {
		t.Fatal(r)
	}
	if r := check(menu("ok"), menu("other")); r.Equal || r.Runs != 3 {
		t.Fatal(r)
	}
	for _, sc := range []Scenario{{Choices: map[string]string{"Choose": "A"}}, {CancelAt: "Choose"}} {
		if r := CompareSimulation(menu("ok"), menu("other"), testCatalog{}, []Scenario{sc}); r.Equal || r.Runs != 3 {
			t.Fatal(r)
		}
	}
	for _, pair := range [][2]any{{"1", 1}, {"", false}} {
		set := func(value any) []byte {
			return graph(act("setclipboard", map[string]any{"WFInput": value}), show("end"))
		}
		if r := check(set(pair[0]), set(pair[1])); r.Equal {
			t.Fatal("typed effect input", pair, r)
		}
	}
	clip := act("setclipboard", map[string]any{"WFInput": "x"})
	if r := check(graph(show("one"), clip, show("two")), graph(clip, show("one"), show("two"))); r.Equal {
		t.Fatal("effect order")
	}
	if r := check(graph(clip, clip, show("end")), graph(clip, show("end"))); r.Equal {
		t.Fatal("effect count")
	}
	if r := check(graph(act("gettext", map[string]any{"WFTextActionText": "unused"}), show("end")), graph(show("end"))); !r.Equal {
		t.Fatal(r)
	}
}
