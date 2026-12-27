package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
)

// M2-032..036. A10 and E10 share the first subject, W05 uses the second.
func TestPackThreeOneGuards(t *testing.T) {
	for _, tc := range []struct {
		subj, pattern string
		pos           int
		want          string
	}{
		{`"order 123 shipped"`, "[0-9]+", 1, "123"}, {`"Parcel 781"`, "[0-9]+", 1, "781"},
		{`"order shipped"`, "[0-9]+", 1, ""}, {`"order 123"`, "[0-9]+", 2, ""}, {`Ask("Order?")`, "[0-9]+", 1, ""}, {`"order 123"`, "[A-Z]+", 1, ""},
	} {
		src := fmt.Sprintf("const hits = matchText('%s', text: %s)\nshow(require(hits[%d]))\n", tc.pattern, tc.subj, tc.pos)
		data, err := compileOld("test.cherri", src, edition.One)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := DecodeNativeShortcutDocument(data)
		if err != nil {
			t.Fatal(err)
		}
		guard, match, read := false, false, false
		for _, a := range doc.Actions {
			guard = guard || strings.HasSuffix(a.Identifier, ".count")
			match = match || strings.HasSuffix(a.Identifier, ".text.match")
			read = read || strings.HasSuffix(a.Identifier, ".getitemfromlist")
		}
		if guard != (tc.want == "") || !match || !read {
			t.Errorf("%s: guard %t, match %t, read %t", src, guard, match, read)
		}
		if tc.want != "" {
			_, r := oneRun(t, src)
			if strings.Join(r.Runs[0].Shown, ",") != "Show: "+tc.want {
				t.Fatal(r.Runs[0].Shown)
			}
		}
	}
}
