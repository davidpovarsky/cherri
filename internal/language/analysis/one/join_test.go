package one

import (
	"strings"
	"testing"
)

func TestOneJoinedProofs(t *testing.T) {
	for _, src := range []string{
		`const fields=splitText("x",separator:",")
if count(fields)>1 {show(fields[2])}`,
		`const data=getDictionary('{"a":0}')
show(data["a"])`,
	} {
		if p := Check(parse("m", src)); len(p.Diagnostics) > 0 {
			t.Fatal(src, p.Diagnostics)
		}
	}
	for _, src := range []string{
		`const fields=splitText("x",separator:",")
if count(fields)>1 {show(fields[2])}
show(fields[2])`,
		`var fields=splitText("x",separator:",")
if count(fields)>1 { fields=splitText("y",separator:",")
show(fields[2])}`,
	} {
		if p := Check(parse("m", src)); len(p.Diagnostics) == 0 || p.Diagnostics[0].Code != "E_ONE_OPTIONAL" {
			t.Fatal(src, p.Diagnostics)
		}
	}
	p := Check(parse("m", "output()"))
	if len(p.Diagnostics) != 1 || !strings.Contains(p.Diagnostics[0].Message, "stop()") {
		t.Fatal(p.Diagnostics)
	}
}
