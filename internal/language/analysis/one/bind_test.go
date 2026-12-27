package one

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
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

func TestOneFormatting(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`quicklook("hello")`, `quickLook("hello")`},
		{`Quick Look("hello")`, `quickLook("hello")`},
		{`copyToClipboard(joinText(["a"], glue: "|"))`, `copyToClipboard(combineText(["a"], separator: "|"))`},
		{`sendMessage("body", recipients: "Ada")`, `sendMessage("body", to: "Ada")`},
		{`selectFiles(selectMultiple: true)`, `selectFile(selectMultiple: true)`},
	} {
		tree := Parse(source.NewFile("m", "m", 1, tc.input))
		if tc.input == `Quick Look("hello")` {
			if len(tree.Diagnostics) == 0 || tree.Diagnostics[0].Code != "E_ONE_TITLE" {
				t.Fatal("accepted a display title")
			}
			tree = parse("m", strings.Replace(tc.input, "Quick Look", strings.TrimPrefix(tree.Diagnostics[0].Message, "Use the action identifier "), 1))
		}
		out, err := Format(tree)
		if err != nil || strings.TrimSpace(out) != tc.want {
			t.Errorf("%s -> %s %v", tc.input, out, err)
		}
		again, err := Format(parse("m", out))
		if err != nil || again != out {
			t.Fatal("unstable format", out)
		}
	}
}
func TestOneCallHelp(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`sendMessage("ok")`, `sendMessage("ok", to: "contact")`},
		{`matchText("abc", patern: "b")`, `matchText("abc", pattern: "b")`},
		{`quickLok("photo")`, `quickLook("photo")`},
		{`getFileSize(selectFile())`, `getFileDetail(selectFile(), detail: .fileSize)`},
		{`adjustDate(currentDate(),add:1)`, `adjustDate(currentDate(), add: 1, unit: .days)`},
		{`logHealthSample("Water")`, `No verified equivalent was found. Check the One catalog.`},
		{`function move(x: Number) {show(x)}
move()`, `move(1)`},
	} {
		result := Check(parse("m", tc.input))
		if len(result.Diagnostics) == 0 || !strings.HasSuffix(result.Diagnostics[0].Message, tc.want) {
			t.Errorf("%s %v", tc.input, result.Diagnostics)
		}
	}
}

func TestOneCatalogSpellings(t *testing.T) {
	for _, v := range schema.NewOneCatalog(schema.DefaultRegistry()).Actions {
		for _, name := range append([]string{v.Name}, v.Aliases...) {
			switch name {
			case "menu", "repeat", "repeat.each", "if", "Search/Spotlight":
				// Control keywords and division already have a grammatical meaning.
				continue
			}
			tree := parse("m", name+"()")
			if len(tree.Diagnostics) != 0 {
				t.Errorf("%s did not parse: %v", name, tree.Diagnostics)
				continue
			}
			call, ok := tree.Body[0].(*s.Call)
			if !ok || Name(call.Path) != name {
				t.Errorf("lost %s", name)
			}
		}
	}
}
