package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
	"howett.net/plist"
)

// macOS 27.3.1, Pack 3. The first result is measured. The second checks
// the semantics of the generated condition when the compiler adds a cast.
func TestPackThreeComparisons(t *testing.T) {
	cases := map[string]struct{ raw, class, generated string }{
		"m3-009": {"YES/NO", "", ""},
		"m3-010": {"YES/NO", "", ""},
		"m3-011": {"YES/NO", "", ""},
		"m3-012": {"YES/NO", "", ""},
		"m3-013": {"YES/NO", "", ""},
		"m3-014": {"YES/NO", "", ""},
		"m3-015": {"YES/NO", "", ""},
		"m3-016": {"YES/NO", "", ""},
		"m3-017": {"YES/NO", "", ""},
		"m3-018": {"YES/NO", "", ""},
		"m3-019": {"stop 5", "Date", "YES"},
		"m3-020": {"no/no", "", ""},
		"m3-022": {"YES", "String", "YES"},
		"m3-023": {"YES", "String", "YES"},
		"m3-024": {"NO", "", ""},
		"m3-025": {"YES", "", ""},
		"m3-028": {"stop 1", "String", "YES"},
		"m3-029": {"YES", "String", "YES"},
		"m3-031": {"stop 5", "String", "YES"},
		"m3-032": {"stop 2", "String", "YES"},
		"m3-033": {"stop 4", "String", "YES"},
		"m3-034": {"NO", "Number", "YES"},
		"m3-035": {"NO", "Number", "YES"},
		"m3-036": {"stop 3", "Boolean", "YES"},
		"m3-037": {"YES", "Number", "YES"},
		"m3-039": {"NO", "", ""},
		"m3-040": {"NO", "Number", "YES"},
		"m3-041": {"20", "", ""},
		"m3-080": {"", "", ""},
	}
	f, err := os.Open("tools/shortcut-apple-run/probes/comparisons.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var probes [][3]json.RawMessage
	if err = json.NewDecoder(reader).Decode(&probes); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 16; i++ {
		want := "YES"
		switch i {
		case 1, 2:
			want = "stop 4"
		case 3, 4, 7:
			want = "stop 5"
		}
		cases[fmt.Sprintf("c4-%02d", i)] = struct{ raw, class, generated string }{raw: want}
	}
	for _, probe := range probes {
		var rows [][]json.RawMessage
		if err = json.Unmarshal(probe[2], &rows); err != nil {
			t.Fatal(err)
		}
		var id string
		if err = json.Unmarshal(rows[0][0], &id); err != nil {
			t.Fatal(err)
		}
		tc, ok := cases[id]
		if !ok {
			continue
		}
		delete(cases, id)
		t.Run(id, func(t *testing.T) {
			var w struct{ WFWorkflowActions []ShortcutAction }
			if err := json.Unmarshal(probe[1], &w); err != nil {
				t.Fatal(err)
			}
			check := func(want string) {
				t.Helper()
				data, err := plist.Marshal(w, plist.XMLFormat)
				if err != nil {
					t.Fatal(err)
				}
				r, err := shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Catalog: newDebugCatalog(), Scenarios: []shortcutdebug.Scenario{{Name: "probe", Input: rows[0][2], TimeZone: "UTC"}}})
				if err != nil || len(r.Runs) == 0 {
					t.Fatalf("%v %+v", err, r.Findings)
				}
				run := r.Runs[0]
				got := run.Output
				if !run.OK {
					got = fmt.Sprintf("stop %d", run.Steps[len(run.Steps)-1].Action)
				}
				if got != want || id == "m3-041" && run.OutputType != "number" || id == "m3-080" && run.OutputType != "" {
					t.Errorf("want %q, got %q (%s) %+v", want, got, run.OutputType, r.Findings)
				}
			}
			data, err := plist.Marshal(w, plist.XMLFormat)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := DecodeNativeShortcutDocument(data)
			if err != nil {
				t.Fatal(err)
			}
			warnings := capturedStderr(t, func() error { nativeComparisonProblems(doc, true); return nil })
			if pos, stops := strings.CutPrefix(tc.raw, "stop "); stops {
				if strings.Count(warnings, "W_NATIVE_CONDITION") != 1 || !strings.Contains(warnings, "If (action "+pos+")") {
					t.Errorf("want warning at %s, got %q", pos, warnings)
				}
			} else if strings.Contains(warnings, "W_NATIVE_CONDITION") {
				t.Errorf("working native condition: %s", warnings)
			}
			check(tc.raw)
			if id == "m3-024" {
				// The whole Split result still differs from the first item
				// after a Text cast. Selecting First is a different operation.
				p := w.WFWorkflowActions[2].WFWorkflowActionParameters
				input := p["WFInput"].(map[string]any)
				input["Variable"] = coerceComparisonInput(input["Variable"], "WFStringContentItem")
				check("NO")
			}
			if tc.class == "" {
				return
			}
			if err := finalizeComparisons(w.WFWorkflowActions, nil, nil); err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, a := range w.WFWorkflowActions {
				if a.WFWorkflowActionIdentifier != "is.workflow.actions.conditional" {
					continue
				}
				ref := pro01RequireNumberInput(a.WFWorkflowActionParameters)
				list, _ := ref["Aggrandizements"].([]any)
				if len(list) == 1 && list[0].(map[string]any)["CoercionItemClass"] == "WF"+tc.class+"ContentItem" {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("expected one %s input, got %d", tc.class, count)
			}
			check(tc.generated)
		})
	}
	if len(cases) > 0 {
		t.Fatalf("missing probes: %v", cases)
	}
}
