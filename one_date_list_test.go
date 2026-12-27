package main

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

// M1-040/M2-022: a Date in an array field becomes localized Text.
func TestPackThreeOneDateList(t *testing.T) {
	const day = `const day=date("2026-01-02 12:00")
`
	for _, src := range []string{`const row=[day]
jsonRequest("https://example.invalid", method: .post, body: {"items":row})`, `const row=[day]
output({"items":row})`, `var row=[day]
output({"items":row})`, `output({"items":[day]})`, `const row=[day]
output([row][1])`, `output([[day]][1])`, `const rows=repeat i for 2 {yield [day]}
output(rows[1])`} {
		data, _, issues := compileOne(s.Parse(source.NewFile("m", "m", 1, day+src)), BuildProfileRelease)
		if len(data) != 0 || len(issues) == 0 || !strings.Contains(issues[0].Message, "localized text") || !strings.Contains(issues[0].Message, "formatDate") || !strings.Contains(issues[0].Message, "index the list directly") {
			t.Errorf("%s: %+v", src, issues)
		}
	}
	_, r := oneRun(t, day+`const row=[day]
output(row[1])`)
	if r.Runs[0].OutputType != "date" {
		t.Fatal(r.Runs[0])
	}
}
