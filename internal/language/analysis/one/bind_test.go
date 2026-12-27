package one

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/source"
	s "github.com/electrikmilk/cherri/internal/language/syntax/one"
)

func parse(path, code string) *s.Program {
	return s.Parse(source.NewFile(source.DocumentID(path), path, 1, code))
}

func TestLink(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lib.cherri"), []byte("export function f(x: Text) -> Text { return x }"), 0600); err != nil {
		t.Fatal(err)
	}
	for i, code := range []string{`import "lib.cherri" as lib
show(lib.f("hi"))`, `alert("x",title:"y")`, `show(splitText("x", separator: ","))`, `alert("x","y")`, `alert("x",title:"y",title:"z")`, `function f(){f()}`, `show(x)`, `repeat i for 1 {repeat i for 1 {show(i)}}`, `import "../outside.cherri" as o
show(1)`} {
		p := Bind(parse(filepath.Join(dir, "main.cherri"), code))
		if (len(p.Diagnostics) == 0) != (i < 3) {
			t.Errorf("%s %v", code, p.Diagnostics)
		}
	}
}

func TestCorpus(t *testing.T) {
	data, err := os.ReadFile("../../syntax/one/testdata/programs.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ ID, Stage, Source string }
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		if !strings.Contains("HESW", tc.ID[:1]) || tc.Stage == "lex" || tc.Stage == "parse" {
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			p := Check(parse("main.cherri", tc.Source))
			if (len(p.Diagnostics) == 0) != (tc.Stage == "ok") {
				t.Errorf("%s %v", tc.Source, p.Diagnostics)
			}
		})
	}
}

func TestInvalidFlow(t *testing.T) {
	for _, code := range []string{
		`var xs=["a","b"]
for value,i in xs {
 show(xs[i])
 xs=["c"]
}`,
		`measure("change") do {stop()}`,
		`show(getDictionary("42"))`,
		`function greet(name: Text="x") -> Text {return name}
show(greet(name:"hi"))`,
		`function greet(name: Text=3) -> Text {return name}
show(greet())`,
	} {
		p := Check(parse("main.cherri", code))
		if len(p.Diagnostics) == 0 || p.Diagnostics[0].Stage != "analysis" {
			t.Errorf("%s %v", code, p.Diagnostics)
		}
	}
}
