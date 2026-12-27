package schema

import (
	"os"
	"strings"
	"testing"
)

func TestOneEverydaySearch(t *testing.T) {
	data, err := os.ReadFile("testdata/one_search.tsv")
	if err != nil {
		t.Fatal(err)
	}
	cat := DefaultOneCatalog()
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 60 {
		t.Fatal(len(rows))
	}
	for _, row := range rows {
		q, want, _ := strings.Cut(row, "\t")
		var got []string
		rank := 0
		for i, v := range cat.Search(q, 3) {
			got = append(got, v.Name)
			if v.Name == want {
				rank = i + 1
			}
		}
		t.Logf("rank=%d %s %s %v", rank, q, want, got)
		if rank == 0 {
			t.Errorf("%s wanted %s in %v", q, want, got)
		}
	}
}

func TestOneSearchFields(t *testing.T) {
	c := DefaultOneCatalog()
	for _, tc := range []struct{ query, action string }{
		{"Get What's On Screen", "getOnScreenContext"},
		{"setClipboard", "copyToClipboard"},
		{"selectFiles", "selectFile"},
	} {
		if hits := c.Search(tc.query, 1); len(hits) != 1 || hits[0].Name != tc.action {
			t.Errorf("%q should rank %s first", tc.query, tc.action)
		}
	}
	// These unique strings live in only one field each.
	v := &OneAction{Name: "sendParcel", Aliases: []string{"mailParcel"}, Action: &ActionSchema{CallableName: "sendParcel", Docs: ActionDocs{Title: "Freight Delivery", Description: "Request a consignment manifest"}}, Labels: []string{"courier"}, LabelAliases: map[string]int{"carrier": 0}}
	x := &OneCatalog{Actions: []*OneAction{{Name: "manifesto", Action: &ActionSchema{}}, v}}
	for _, q := range []string{"parcel", "mail", "delivery", "consignment", "courier", "carrier"} {
		if hits := x.Search(q, 1); len(hits) != 1 || hits[0] != v {
			t.Errorf("missing field for %q", q)
		}
	}
}
