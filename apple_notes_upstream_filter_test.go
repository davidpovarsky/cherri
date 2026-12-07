package main

import (
	"github.com/electrikmilk/cherri/internal/language/schema"
	"howett.net/plist"
	"reflect"
	"testing"
)

// Original upstream tests/documents.cherri cases. Expected fields follow
// its original DSL and limit helper, independently of our native factory.
func TestAppleNotesUpstreamFilterCompatibility(t *testing.T) {
	var cases = []struct {
		name, source string
		params       map[string]any
	}{
		{"empty", "filterNotes()", map[string]any{"WFContentItemLimitEnabled": false}},
		{"sort", `filterNotes("Last Modified Date")`, map[string]any{"WFContentItemSortProperty": "Last Modified Date", "WFContentItemLimitEnabled": false}},
		{"order", `filterNotes("Last Modified Date", "Latest First")`, map[string]any{"WFContentItemSortProperty": "Last Modified Date", "WFContentItemSortOrder": "Latest First", "WFContentItemLimitEnabled": false}},
		{"limit", `filterNotes("Name", "A to Z", 10)`, map[string]any{"WFContentItemSortProperty": "Name", "WFContentItemSortOrder": "A to Z", "WFContentItemLimitNumber": int64(10), "WFContentItemLimitEnabled": true}},
		{"nil_sort_limit", "filterNotes(nil, nil, 3)", map[string]any{"WFContentItemLimitNumber": int64(3), "WFContentItemLimitEnabled": true}},
	}
	for _, tc := range cases {
		for _, legacy := range []bool{true, false} {
			t.Run(tc.name+"/"+appleNotesFilterMode(legacy), func(t *testing.T) {
				root, err := compileHybridSource(tc.source+"\n", legacy)
				if err != nil {
					t.Fatal(err)
				}
				check := func(root map[string]any) {
					t.Helper()
					rows, ok := root["WFWorkflowActions"].([]any)
					expectedActions := 1
					if !legacy {
						// V2 explicitly discards an unused array result.
						expectedActions = 2
					}
					if !ok || len(rows) != expectedActions {
						t.Fatalf("upstream call action count=%d, want%d", len(rows), expectedActions)
					}
					if !legacy && !plistValuesStrictlyEqual(rows[1], map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions.nothing"}) {
						t.Fatal("V2 array-result discard changed")
					}
					action := debugParamMap(rows[0])
					if action["WFWorkflowActionIdentifier"] != appleNotesFilterIdentifier || !plistValuesStrictlyEqual(p15Param(action), tc.params) {
						t.Fatalf("upstream parameters were reinterpreted: %s", firstPlistDiffPath(tc.params, p15Param(action), ""))
					}
				}
				check(root)
				for _, observed := range p15NativeImportRoundTrip(t, "notes-upstream-"+tc.name, root, plist.XMLFormat, plist.BinaryFormat) {
					check(observed.compiled)
				}
			})
		}
	}
	def, found := schema.DefaultRegistry().LookupAction("filterNotes")
	if !found || def.AppleIdentifier != appleNotesFilterIdentifier || def.AppIntent != nil || len(def.Parameters) != 3 {
		t.Fatal("upstream signature or descriptor boundary changed")
	}
	var names = []string{"sortBy", "orderBy", "limit"}
	var keys = []string{"WFContentItemSortProperty", "WFContentItemSortOrder", "WFContentItemLimitNumber"}
	for i, p := range def.Parameters {
		if p.Label != names[i] || p.WireKey != keys[i] || !p.Optional || p.DefaultValue != nil {
			t.Fatal("upstream parameter contract changed")
		}
	}
	if !reflect.DeepEqual(def.Parameters[0].EnumValues, []string{"Creation Date", "Folder", "Last Modified Date", "Name", "Random"}) ||
		!reflect.DeepEqual(def.Parameters[1].EnumValues, []string{"Latest First", "Oldest First", "A to Z", "Z to A", "Ascending", "Descending"}) {
		t.Fatal("upstream enum values changed")
	}
}

func TestAppleNotesUpstreamFilterRejectsNativeReinterpretation(t *testing.T) {
	for _, mode := range []string{string(MobileCompileModeLegacy), string(MobileCompileModeV2)} {
		for _, source := range []string{`filterNotes({"Name":"x"})`, `filterNotes("Unknown")`, `filterNotes("Name","Unknown")`, `filterNotes(nil,nil,nil,false,2)`} {
			t.Run(mode+"/"+source, func(t *testing.T) {
				if got := compileForMobileMode(source+"\n", "Invalid upstream Notes call", mode, false); got.OK || got.PlistBase64 != "" || got.SignedBase64 != "" || got.Error == "" {
					t.Fatal("invalid upstream call was silently reinterpreted")
				}
			})
		}
	}
}
