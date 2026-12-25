/*
 * Copyright (c) Cherri
 */

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

func debugV2Source(t *testing.T, content string, profile BuildProfile, scenarios ...shortcutdebug.Scenario) shortcutdebug.Report {
	t.Helper()
	var path = filepath.Join(t.TempDir(), "sample.cherri")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var data, origins, err = compileV2ForDebug(path, profile)
	if err != nil {
		t.Fatal(err)
	}
	var report, debugErr = shortcutdebug.Debug(shortcutdebug.Options{Plist: data, Lines: origins.lines, Macros: origins.macros,
		Catalog: newDebugCatalog(), Scenarios: scenarios, Release: profile == BuildProfileRelease})
	if debugErr != nil {
		t.Fatal(debugErr)
	}
	return report
}

func TestDebugReportsEveryAuthoredStepWithItsLine(t *testing.T) {
	var report = debugV2Source(t, `let name = "Dana"
var total = 0
for part in ["a", "b"] {
    total += 1
}
function double(value: Number) -> Number {
    return value * 2
}
output(f"{name} {double(total)}")
`, BuildProfileDebug)
	if !report.OK || report.Status != "passed" || report.Runs[0].Output != "Dana 4" {
		t.Fatalf("%s %q %+v", report.Status, report.Runs[0].Output, report.Findings)
	}
	var call bool
	for _, step := range report.Runs[0].Steps {
		if strings.Contains(step.In, "cherri") || strings.Contains(step.Name, "cherri") {
			t.Fatalf("compiler plumbing reached the report: %+v", step)
		}
		if step.In == "double(2)" {
			call = step.Line == 9 && step.Out == "4"
		}
	}
	if !call {
		t.Fatal("the function call is missing, or has the wrong line or result")
	}
}

// Source lines and macro marks are for the report only.
func TestDebugOriginsDoNotChangeTheShortcut(t *testing.T) {
	var content = "let a = number(1)\ndebugLog()\nif a > 0 { show(f\"{a}\") }\ndebugShowLogs()\n"
	var compile = func(origins *actionOrigins) string {
		var data, err = CompileSourceToPlistWithOptions("same.cherri", content, CompileOptions{DeriveUUIDs: true, actionOrigins: origins})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	var origins actionOrigins
	if compile(nil) != compile(&origins) {
		t.Fatal("asking for origins changed the compiled Shortcut")
	}
	if len(origins.macros) == 0 || origins.lines[0] != 1 {
		t.Fatalf("%+v", origins)
	}
}

func TestReleaseBuildIsCleanAndBehavesTheSame(t *testing.T) {
	var content = "debugClearLogs()\nlet a = number(20)\ndebugLog()\nlet b = a * 2\ndebugTraceEvent(\"after\", \"math\")\ndebugShowLogs()\noutput(f\"{b}\")\n"
	var debugBuild, release = debugV2Source(t, content, BuildProfileDebug), debugV2Source(t, content, BuildProfileRelease)
	if !debugBuild.OK || !release.OK {
		t.Fatalf("debug %+v release %+v", debugBuild.Findings, release.Findings)
	}
	if debugBuild.Runs[0].Output != "40" || release.Runs[0].Output != "40" {
		t.Fatalf("debug %q release %q", debugBuild.Runs[0].Output, release.Runs[0].Output)
	}
	if len(debugBuild.Runs[0].Shown) != 1 || len(release.Runs[0].Shown) != 0 {
		t.Fatalf("only the debug build shows its log: %v %v", debugBuild.Runs[0].Shown, release.Runs[0].Shown)
	}
}

// An action that only a log reads is still the author's.
func TestDebugKeepsLoggedStepsInTheReport(t *testing.T) {
	var report = debugV2Source(t, "text(\"value\")\ndebugLog()\nshow(\"done\")\ndebugShowLogs()\n", BuildProfileDebug)
	if steps := report.Runs[0].Steps; len(steps) != 2 || steps[0].Out != "value" || steps[0].Line != 1 {
		t.Fatalf("%+v", steps)
	}
}

// The label loop runs inside the log loop, and the whole macro may run inside
// the author's loop. Each has to read its own level's item.
func TestDebugLogLabelsReachThePreview(t *testing.T) {
	for name, content := range map[string]string{
		"top level":   "text(\"value\")\ndebugLog(withDates: false, showLogs: false, showLogsAsText: true, label: \"TAG\")\n",
		"inside loop": "for outer in [\"x\"] {\n    text(\"value\")\n    debugLog(withDates: false, showLogs: false, showLogsAsText: true, label: \"TAG\")\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			var report = debugV2Source(t, content, BuildProfileDebug)
			if got := strings.Join(report.Runs[0].Shown, "|"); !report.OK || !strings.Contains(got, "TAG: value") {
				t.Fatalf("shown %q findings %+v", got, report.Findings)
			}
		})
	}
}

// These used to compile into an addition, which is never equal to "true".
func TestTextTestsWorkAsValues(t *testing.T) {
	for _, operator := range []string{"beginsWith", "endsWith", "contains"} {
		for operand, want := range map[string]string{"a": "no", "z": "yes"} {
			var report = debugV2Source(t, "let s = text(\"abca\")\nif !(s "+operator+" \""+operand+"\") { output(\"yes\") } else { output(\"no\") }\n", BuildProfileDebug)
			if !report.OK || report.Runs[0].Output != want {
				t.Fatalf("%s %s: got %q, want %q: %+v", operator, operand, report.Runs[0].Output, want, report.Findings)
			}
		}
	}
}

func TestUnknownActionsGetSuggestions(t *testing.T) {
	var message = withActionSuggestions(`semantic error: unknown action or function "getNumber" at x.cherri:1:1-1:9`)
	if !strings.Contains(message, "Similar actions: getNumbers") {
		t.Fatal(message)
	}
}

func TestDebugScenarioFiles(t *testing.T) {
	var path = filepath.Join(t.TempDir(), "s.json")
	for content, count := range map[string]int{`{"name":"a"}`: 1, `[{"name":"a"},{"input":1}]`: 2, `{"expects":{}}`: 0, `nope`: 0} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		var scenarios, err = readDebugScenarios(path)
		if len(scenarios) != count || (count == 0) != (err != nil) {
			t.Fatalf("%s: %d scenarios, %v", content, len(scenarios), err)
		}
	}
}

// Apple's "has any value" is true for an empty text, so ?? also has to compare
// with one. Other empty values and the falsy ones keep their meaning.
func TestCoalesceReplacesEmptyTextOnly(t *testing.T) {
	var values = map[string]string{
		`let v = ""`:  "fallback",
		`let v = " "`: " ",
		`let v = "x"`: "x",
		`let v = 0`:   "0",
		`let d = {"k": ""}` + "\n" + `let v = d["k"]`:      "fallback",
		`let d = {"k": 0}` + "\n" + `let v = d["k"]`:       "0",
		`let d = {"k": 1}` + "\n" + `let v = d["missing"]`: "fallback",
		`var v: Text? = none`:                              "fallback",
		`var v: Text? = ""`:                                "fallback",
		`let v = text("")`:                                 "fallback",
		`let v = trimWhitespace("  ")`:                     "fallback",
	}
	for source, want := range values {
		var report = debugV2Source(t, source+"\nlet r = v ?? \"fallback\"\noutput(f\"{r}\")\n", BuildProfileDebug)
		if got := report.Runs[0].Output; got != want {
			t.Errorf("%s: %q, want %q %+v", source, got, want, report.Findings)
		}
	}
}
