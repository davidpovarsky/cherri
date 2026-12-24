/*
 * Copyright (c) Cherri
 */

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Agents get the full debug report from every build without asking, and what
// the user installs holds no debugging action.
func TestSkillBuildAlwaysDebugsAndDeliversClean(t *testing.T) {
	var f = p15NewEditFixture(t)
	matchManifestToBinary(t, f)
	var source = filepath.Join(f.root, "sample.cherri")
	p15InstallWrite(t, source, []byte("text(\"value\")\ndebugLog()\nshow(\"done\")\ndebugShowLogs()\n"))
	var build = func(name string, extra ...string) (string, error) {
		return f.run(t, "build", append([]string{p15EditPath(source), p15EditPath(filepath.Join(f.root, name+".shortcut"))}, extra...)...)
	}
	for name, flags := range map[string][]string{"work": {"--unsigned"}, "clean": {"--unsigned", "--release"}} {
		if out, err := build(name, flags...); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		var report struct {
			OK   bool
			Runs []struct{ Steps []any }
		}
		if err := json.Unmarshal(p15InstallRead(t, filepath.Join(f.root, name+".debug.json")), &report); err != nil || !report.OK || len(report.Runs[0].Steps) != 2 {
			t.Fatalf("%s: %v %+v", name, err, report)
		}
		var logged = strings.Contains(string(p15InstallRead(t, filepath.Join(f.root, name+".shortcut"))), "__cherri_debug_log")
		if logged != (name == "work") {
			t.Fatalf("%s: holds debugging actions: %v", name, logged)
		}
	}
	var scenarios = filepath.Join(f.root, "scenarios.json")
	p15InstallWrite(t, scenarios, []byte(`{"expect":{"shown":["something else"]}}`))
	var out, err = build("signed", "--signed", "--scenarios="+p15EditPath(scenarios))
	if err == nil || !strings.Contains(out, "CHERRI_DEBUG_ERRORS") {
		t.Fatalf("a failed expectation did not stop signing: %v\n%s", err, out)
	}
	if _, statErr := os.Stat(filepath.Join(f.root, "signed.shortcut")); statErr == nil {
		t.Fatal("a failing Shortcut was delivered")
	}
}

// The packaged Skill pins a released compiler. This test is about the scripts,
// so it pins the compiler it was built with.
func matchManifestToBinary(t *testing.T, f p15EditFixture) {
	t.Helper()
	var output, err = exec.Command(f.binary, "--capabilities-json").Output()
	if err != nil {
		t.Fatal(err)
	}
	var path = filepath.Join(f.skill, "compatibility-manifest.json")
	var capabilities, manifest map[string]any
	if json.Unmarshal(output, &capabilities) != nil || json.Unmarshal(p15InstallRead(t, path), &manifest) != nil {
		t.Fatal("unreadable capabilities or manifest")
	}
	for key := range manifest {
		if value, found := capabilities[key]; found {
			manifest[key] = value
		}
	}
	var data, encodeErr = json.Marshal(manifest)
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	p15InstallWrite(t, path, data)
}
