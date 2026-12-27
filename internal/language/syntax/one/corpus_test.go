package one

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
)

func parse(s string) *Program { return Parse(source.NewFile("case", "case", 1, s)) }

type programCase struct{ ID, Stage, Source, Tokens string }

func programs(t testing.TB) []programCase {
	t.Helper()
	data, err := os.ReadFile("testdata/programs.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []programCase
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}
func TestPrograms(t *testing.T) {
	for _, c := range programs(t) {
		t.Run(c.ID, func(t *testing.T) {
			var p = parse(c.Source)
			if c.Stage != "lex" {
				var kinds []string
				for _, tok := range p.Tokens[:len(p.Tokens)-1] {
					kinds = append(kinds, tok.Kind)
				}
				if got := strings.Join(kinds, " "); got != c.Tokens {
					t.Fatalf("proof tokens %q got %q", c.Tokens, got)
				}
			}
			var got string
			for _, d := range p.Diagnostics {
				got = d.Stage
				if got == "lex" {
					break
				}
			}
			var want string
			if c.Stage == "lex" || c.Stage == "parse" {
				want = c.Stage
			}
			if got == "" {
				stable(t, p)
			}
			if got != want {
				t.Fatalf("want %q got %q %v", want, got, p.Diagnostics)
			}
		})
	}
}
