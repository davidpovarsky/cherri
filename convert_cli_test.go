package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/convert"
	"github.com/electrikmilk/cherri/internal/language/edition"
)

func conversionFixture(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.cherri")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConvertPreviewAndExclusiveExport(t *testing.T) {
	text := "// greeting\nlet who = \"Ada\"\n\nshow(f\"🧭 {who}\")\n"
	path := conversionFixture(t, text)
	dest := filepath.Join(filepath.Dir(path), "new.cherri")
	r := runConversion(path, []edition.ID{edition.V2}, "", false)
	// The source materializes a literal that the preview inlines.
	// Record that graph change and still require equivalent execution.
	if r.Class != "same behaviour in simulation" || r.Simulation == nil || !r.Simulation.Equal || r.Simulation.Runs != 1 || len(r.Differences) == 0 || r.Differences[0].Path != "WFWorkflowActions.length" || r.Differences[0].A != 3 || r.Differences[0].B != 2 || r.Status != "converted, with a listed difference" || !strings.Contains(r.Preview, "// greeting\nconst who = \"Ada\"\n\nshow(\"🧭 {who}\")") {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	write := runConversion(path, []edition.ID{edition.V2}, dest, false)
	if write.Preview != r.Preview {
		t.Fatalf("%+v", write)
	}
	for _, target := range []string{path, dest} {
		if c := runConversion(path, nil, target, false); c.Preview != "" || c.Reason == "" {
			t.Fatalf("collision %+v", c)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != text {
		t.Fatal("changed source", err)
	}
	again := runConversion(dest, []edition.ID{edition.One}, "", false)
	if again.Class != "same graph" || again.Status != "converted and verified equal" || len(again.Differences) != 0 || again.Preview != r.Preview {
		t.Fatalf("not idempotent: %+v", again)
	}
}

func TestConvertErrorsAndExactArchive(t *testing.T) {
	bad := conversionFixture(t, "show(\"good\")\nmissingAction()\n")
	if r := runConversion(bad, nil, bad+".one.cherri", false); r.Line != 2 || r.Preview != "" || !strings.Contains(r.Reason, "missingAction") {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(bad + ".one.cherri"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	path := conversionFixture(t, "show(\"hello\")\n")
	dest := path + ".one.cherri"
	if r := runConversion(path, []edition.ID{edition.V2, edition.Legacy}, "", false); r.Reason == "" {
		t.Fatal("conflicting editions accepted")
	}
	r := runConversion(path, nil, dest, true)
	if !r.Archive || !strings.Contains(r.Preview, "native.workflow(") || len(r.Differences) > 0 {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Stat(dest + ".sources.json"); err != nil {
		t.Fatal(err)
	}
	if r := runConversion(path, nil, path, true); r.Reason == "" {
		t.Fatal("archive overwrote original")
	}
	if _, err := os.Stat(path + ".sources.json"); !os.IsNotExist(err) {
		t.Fatal("orphaned sidecar", err)
	}
}

func TestConvertDetectDependencyDrift(t *testing.T) {
	path := conversionFixture(t, "#include 'part.cherri'\nshow(answer)\n")
	part := filepath.Join(filepath.Dir(path), "part.cherri")
	if err := os.WriteFile(part, []byte("const answer = 42\n"), 0600); err != nil {
		t.Fatal(err)
	}
	snap := newSnapshot(edition.Legacy)
	if src, err := snap.readSource(path); err != nil || !strings.Contains(src, "const answer") {
		t.Fatal(src, err)
	}
	if err := os.WriteFile(part, []byte("const answer = 7\n"), 0600); err != nil {
		t.Fatal(err)
	}
	target := path + ".one.cherri"
	if err := snap.publish(target, &conversion{Preview: "show(42)"}); err == nil {
		t.Fatal("published stale conversion")
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestConvertV2PositionAndFallback(t *testing.T) {
	path := conversionFixture(t, `let names = ["A", "B"]
for (i, name) in names {
    show(f"{i}: {name}")
    show(names[i] ?? "missing")
}
show(names[0])
repeat k for 2 {
    show(k)
}
`)
	r := runConversion(path, nil, "", false)
	for _, fragment := range []string{"for name, i in names", "(i - 1)", "names[i] ??", "names[1]", "repeat k for 2", "show(k)"} {
		if !strings.Contains(r.Preview, fragment) {
			t.Fatalf("%s missing: %+v", fragment, r)
		}
	}
}

func TestConvertArchiveIntegrity(t *testing.T) {
	path := conversionFixture(t, "show(\"ok\")\n")
	dest := path + ".one.cherri"
	r := runConversion(path, nil, dest, true)
	if !r.Archive {
		t.Fatal(r.Reason)
	}
	if err := os.WriteFile(dest+".sources.json", []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if c := runConversion(dest, []edition.ID{edition.One}, "", false); c.Reason == "" || c.Preview != "" {
		t.Fatal("corrupt bundle accepted")
	}
}

func TestConvertClassicProjection(t *testing.T) {
	draft, err := convert.Write("old.cherri", `// comment
const names = list("A", "B")
for name, i in names {
    show("{i}: {name}")
}
const x = getListItem(names, 1)
show("{x}")
`, edition.Original, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`const names = ["A", "B"]`, `for name, i in names`, `show("{i}: {name}")`, `getListItem(names, index: 1)`} {
		if !strings.Contains(draft.Text, part) {
			t.Fatalf("missing %s in %s", part, draft.Text)
		}
	}
}

func TestConvertClassicFileProperty(t *testing.T) {
	d, err := convert.Write("file.cherri", `@body = "object body"
const named = setName(@body, "qa.txt")
const propertyName = "{named['Name']}"
show("{propertyName}")
`, edition.Legacy, nil)
	if err != nil || !strings.Contains(d.Text, "getName(named)") || strings.Contains(d.Text, "getDictionary") {
		t.Fatalf("%s: %v", d.Text, err)
	}
}

func TestConvertIncludeLocation(t *testing.T) {
	entry := conversionFixture(t, "// heading\n#include 'part.cherri'\nshow(answer)\n")
	part := filepath.Join(filepath.Dir(entry), "part.cherri")
	if err := os.WriteFile(part, []byte("// value\nconst answer = 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	snap := newSnapshot(edition.Legacy)
	if _, err := snap.readSource(entry); err != nil {
		t.Fatal(err)
	}
	if got := snap.locate(entry, convert.Problem{Line: 3, Reason: "bad value"}); !strings.Contains(got.Error(), "part.cherri:2: bad value") {
		t.Fatal(got)
	}
	if got := snap.locate(entry, convert.Problem{Line: 5, Reason: "show"}); got.Error() != "line 3: show" {
		t.Fatal(got)
	}
}

func TestConvertClassicMenuLocation(t *testing.T) {
	input := "#define name Sample\nmenu \"Select\" {\nitem \"a\":\n show(\"A\")\nitem \"b\":\n show(\"B\")\n}\nshow(\"Done\")\n"
	d, err := convert.Write("main.cherri", input, edition.Original, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(d.Text, "\n") {
		if strings.Contains(line, "Done") && d.Original(i+1) == 8 {
			return
		}
	}
	t.Fatalf("%s, lines %v", d.Text, d.Lines)
}

func TestConvertArchiveReexport(t *testing.T) {
	path := conversionFixture(t, "show(\"hey\")\n")
	first, second := path+".a.cherri", path+".b.cherri"
	a := runConversion(path, nil, first, true)
	b := runConversion(first, []edition.ID{edition.One}, second, false)
	if !a.Archive || !b.Archive || a.Preview != b.Preview {
		t.Fatalf("failed re-export: %+v %+v", a, b)
	}
	original, err := os.ReadFile(first + ".sources.json")
	if err != nil {
		t.Fatal(err)
	}
	repeat, err := os.ReadFile(second + ".sources.json")
	if err != nil || string(repeat) != string(original) {
		t.Fatal("original bundle lost", err)
	}
	poisoned := strings.Replace(string(original), conversionDigest([]byte("show(\"hey\")\n")), strings.Repeat("0", 64), 1)
	if err := os.WriteFile(second+".sources.json", []byte(poisoned), 0600); err != nil {
		t.Fatal(err)
	}
	c := runConversion(second, []edition.ID{edition.One}, "", false)
	if !strings.Contains(c.Reason, "hash mismatch") || c.Preview != "" {
		t.Fatalf("accepted corrupt hash: %+v", c)
	}
}

func TestConvertJoinedSlots(t *testing.T) {
	path := conversionFixture(t, `let matches = matchText(r"abc", text: "alpha")
let later = adjustDate(currentDate(), operation: "Add", unit: qty(2, "days"))
show(later)
nothing()
`)
	r := runConversion(path, []edition.ID{edition.V2}, "", false)
	for i, want := range []string{`matchText("alpha", pattern: 'abc')`, `adjustDate(currentDate(), add: qty(2, "days"))`, "show(later)"} {
		pos := strings.Index(r.Preview, want)
		if pos < 0 {
			t.Fatal(want, r)
		}
		line := strings.Count(r.Preview[:pos], "\n")
		if line >= len(r.Lines) || r.Lines[line] != i+1 {
			t.Fatal("source position", want, r.Lines)
		}
	}
	if strings.Contains(r.Preview, "nothing()") || strings.Contains(r.Preview, "require(") {
		t.Fatal(r.Preview)
	}
}

func TestConvertMacroProjection(t *testing.T) {
	path := "internal/shortcutcompare/testdata/compiled-cache-scopes/v2.cherri"
	r := runConversion(path, []edition.ID{edition.V2}, "", false)
	if !strings.Contains(r.Preview, `cache("binding-scalar", ttl: 300, global: false) do`) || !strings.Contains(r.Preview, "yield 0") {
		t.Fatalf("macro copy lost its One view: %+v", r)
	}
}
