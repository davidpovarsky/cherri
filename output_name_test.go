package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func capturedStderr(t *testing.T, run func() error) string {
	t.Helper()
	var reader, writer, err = os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var previous = os.Stderr
	os.Stderr = writer
	var runErr = run()
	os.Stderr = previous
	_ = writer.Close()
	var data, _ = io.ReadAll(reader)
	if runErr != nil {
		t.Fatal(runErr)
	}
	return string(data)
}

func TestCompileReportsInstalledName(t *testing.T) {
	var dir = t.TempDir()
	var path = filepath.Join(dir, "source.cherri")
	if err := os.WriteFile(path, []byte("shortcut \"iTorah Beta\" {\n}\nshow(\"hi\")\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		out, installed string
	}{{"", "source"}, {"iTorah Beta-20261227.shortcut", "iTorah Beta-20261227"}, {"iTorah Beta.shortcut", ""}} {
		var out = c.out
		if out != "" {
			out = filepath.Join(dir, out)
		}
		var text = capturedStderr(t, func() error { return CompileFileV2(path, out, true) })
		if c.installed == "" {
			if text != "" {
				t.Fatalf("unexpected note: %s", text)
			}
			continue
		}
		if !strings.Contains(text, `installs as "`+c.installed+`"`) || !strings.Contains(text, `Name the file "iTorah Beta.shortcut"`) {
			t.Fatalf("missing note for %q: %q", c.out, text)
		}
	}
}

func TestInstalledNameNote(t *testing.T) {
	if installedNameNote("", "a.shortcut") != "" || installedNameNote("תפריט", "/x/תפריט.shortcut") != "" {
		t.Fatal("unexpected note")
	}
	if note := installedNameNote("A/B", "a.shortcut"); !strings.Contains(note, "Rename the shortcut after importing") {
		t.Fatal(note)
	}
}

func TestOneInstalledNameNote(t *testing.T) {
	var path = conversionFixture(t, "shortcut \"Declared One\" {\n}\nconst greeting = \"Hi\"\nshow(greeting)\n")
	var request, err = selectEdition([]string{"build", path, "--edition=one", "--skip-sign"})
	if err != nil {
		t.Fatal(err)
	}
	var note = capturedStderr(t, request.runOne)
	if !strings.Contains(note, `installs as "sample"`) || !strings.Contains(note, `Name the file "Declared One.shortcut"`) {
		t.Fatal(note)
	}
	if data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "sample.shortcut")); err != nil || oneGraph(data) != nil {
		t.Fatal("missing or invalid One build", err)
	}
}
