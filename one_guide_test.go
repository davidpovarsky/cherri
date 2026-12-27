package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/edition"
	"github.com/electrikmilk/cherri/internal/language/service"
)

func TestOneGuide(t *testing.T) {
	b, err := os.ReadFile("docs/language-one/guide.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), "\n") > 250 {
		t.Fatal("keep the guide short")
	}
	blocks := regexp.MustCompile("(?s)```([^\\n]+)\\n(.*?)\\n```").FindAllStringSubmatch(string(b), -1)
	examples := 0
	for _, block := range blocks {
		if block[1] == "sh" {
			continue
		}
		if block[1] != "one" {
			t.Fatalf("unverified guide dialect %s", block[1])
		}
		examples++
		t.Run(fmt.Sprint(examples), func(t *testing.T) { oneRun(t, block[2]) })
	}
	if examples == 0 || strings.Count(string(b), "```") != 2*len(blocks) {
		t.Fatal("missing or unverified example")
	}
}

func TestOneTools(t *testing.T) {
	for _, args := range [][]string{{"docs", "splitText", "--edition=one"}, {"lsp", "--edition=one"}} {
		r, err := selectEdition(args)
		if err != nil || r.id != edition.One {
			t.Fatal(r, err)
		}
	}
	for name, parts := range map[string][]string{"splitText": {"primary text", "separator: Text", "-> List<Text>"}, "adjustDate": {"primary date", "operation: Text", ".add", "qty(", "-> Date"}} {
		docs, err := service.OneActionDocs(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range parts {
			if !strings.Contains(docs, part) {
				t.Fatalf("%s missing %s", docs, part)
			}
		}
	}
}
