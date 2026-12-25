package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/shortcutdebug"
)

// The simulated run follows Apple's engine: a comparison that lost its number
// type gives the wrong answer or stops there, exactly like on a device.
func TestNumericConditionsKeepTheirNumber(t *testing.T) {
	for source, value := range map[string]string{
		"var m = 4\nlet s = m":                                                            "s",
		"let items = [3, 4]\nlet s = items[1]":                                            "s",
		"let d: Map<Text, Number> = {\"n\": 4}\nlet s = d[\"n\"] ?? 0":                    "s",
		"function same(n: Number) -> Number {\n    return n\n}\nlet s = same(4)":          "s",
		"var s = 1\nfor n in [2, 4] {\n    s = n\n}":                                      "s",
		"let yes = true\nlet s = if yes { yield 4 } else { yield 5 }":                     "s",
		"var a = 4\nvar b = 0\nfor n in [1, 2] {\n    b = a\n    a = n + 2\n}\nlet s = a": "s",
	} {
		for comparison, want := range map[string]string{"!= 4": "no", "== 4": "yes", "> 3": "yes", "<= 3": "no"} {
			var program = fmt.Sprintf("%s\nvar r = \"no\"\nif %s %s { r = \"yes\" }\noutput(r)\n", source, value, comparison)
			var report = debugV2Source(t, program, BuildProfileDebug)
			if got := report.Runs[0].Output; got != want {
				t.Errorf("%s %s: %q, want %q %+v", source, comparison, got, want, report.Findings)
			}
		}
	}
}

func TestDictionariesAndListsStayWholeInsideADictionary(t *testing.T) {
	var before = "let inner = {\"a\": 1}\nlet words = [\"x\", \"y\"]\nlet one = [\"x\"]\nvar empty: List<Text> = []\n"
	for value, want := range map[string]string{
		`{"k": inner}`:                           `{"k":{"a":1}}`,
		`{"k": words}`:                           `{"k":["x","y"]}`,
		`{"k": one}`:                             `{"k":["x"]}`,
		`{"k": empty}`:                           `{"k":[]}`,
		`{"k": {"m": inner, "l": [inner, one]}}`: `{"k":{"l":[{"a":1},["x"]],"m":{"a":1}}}`,
		`{"k": f"{inner}"}`:                      `{"k":"{\"a\":1}"}`,
	} {
		var report = debugV2Source(t, before+"let made = "+value+"\noutput(f\"{made}\")\n", BuildProfileDebug)
		if got := report.Runs[0].Output; got != want {
			t.Errorf("%s: %s, want %s %+v", value, got, want, report.Findings)
		}
	}
}

// A list that arrives as text is one item for the function that receives it.
func TestListArgumentsKeepTheirItems(t *testing.T) {
	var source = `function size(items: List<Text>) -> Number {
    return count(items)
}
function optional(items: List<Text>? = none) -> Text {
    let use = items ?? ["a", "b"]
    let n = count(use)
    return f"{n}"
}
let words = ["x", "y", "z"]
let one = ["x"]
output(f"{size(words)} {size(one)} {optional(words)} {optional(one)} {optional()}")
`
	var report = debugV2Source(t, source, BuildProfileDebug)
	if got := report.Runs[0].Output; got != "3 1 3 1 2" {
		t.Errorf("%q %+v", got, report.Findings)
	}
}

func TestLegacyFunctionsMayOmitArguments(t *testing.T) {
	// The Legacy compiler exits the process on errors, so it needs the real binary.
	var binary = roundTripBinary(t)
	var path = filepath.Join(t.TempDir(), "omitted.cherri")
	var source = `function greet(text name, text salutation = "Hello", number times = 2) {
    output("{@salutation} {@name} {@times}")
}
function read(dictionary d) {
    const v = getValue(@d, "list")
    const size = count(v)
    output("{size}")
}
function total(array items, text ?note) {
    const n = count(@items)
    output("{n}")
}
@items: array
@items += "x"
@items += "y"
const a = greet("Dana")
const b = greet("Dana", "Hi")
const c = greet("Dana", "Hi", 5)
const d = total(@items)
@map = {"list": ["p", "q", "r"]}
const e = read(@map)
output("{a}, {b}, {c}, {d}, {e}")
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	var output, _ = exec.Command(binary, "debug", path, "--legacy", "--no-apple").Output()
	var report shortcutdebug.Report
	if err := json.Unmarshal(output, &report); err != nil || len(report.Runs) == 0 {
		t.Fatalf("%v: %s", err, output)
	}
	if got := report.Runs[0].Output; got != "Hello Dana 2, Hi Dana 2, Hi Dana 5, 2, 3" {
		t.Errorf("%q %+v", got, report.Findings)
	}
}

// An imported dictionary may hold a variable of any type. Written as text, the
// value would be lost when the imported source is compiled again.
func TestImportsKeepWholeDictionaryFields(t *testing.T) {
	var binary = roundTripBinary(t)
	var folder = t.TempDir()
	var run = func(args ...string) []byte {
		var command = exec.Command(binary, append(args, "--no-ansi")...)
		command.Dir = folder
		var output, err = command.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v %s", args, err, output)
		}
		return output
	}
	var source = `let inner = {"a": 1}
let words = ["x", "y"]
let whole = {"k": inner, "l": words, "deep": [{"m": inner}]}
output(f"{whole}")
`
	if err := os.WriteFile(filepath.Join(folder, "whole.cherri"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	run("whole.cherri", "--skip-sign")
	for _, mode := range [][]string{nil, {"--legacy"}, {"--fidelity=hybrid"}} {
		var name = "copy" + strings.Trim(strings.Join(mode, ""), "-=")
		var data, err = os.ReadFile(filepath.Join(folder, "whole_unsigned.shortcut"))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(folder, name+".shortcut"), data, 0o600); err != nil {
			t.Fatal(err)
		}
		run(append([]string{"--import=" + name + ".shortcut"}, mode...)...)
		var debugArgs = []string{"debug", name + ".cherri", "--no-apple"}
		if name == "copylegacy" {
			debugArgs = append(debugArgs, "--legacy")
		}
		var command = exec.Command(binary, debugArgs...)
		command.Dir = folder
		var output, _ = command.Output()
		var report shortcutdebug.Report
		if err = json.Unmarshal(output, &report); err != nil || len(report.Runs) == 0 {
			t.Fatalf("%s: %v %s", name, err, output)
		}
		if got := report.Runs[0].Output; got != `{"deep":[{"m":{"a":1}}],"k":{"a":1},"l":["x","y"]}` {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// The macros write their conditions with native references of their own.
func TestMacroConditionsKeepTheirNumber(t *testing.T) {
	for _, profile := range []BuildProfile{BuildProfileDebug, BuildProfileRelease} {
		var report = debugV2Source(t, `let names = paginateSelect("https://example.com/items", maxPages: 5) { item in
    yield f"{item["name"]}"
}
show(f"{count(names)} names")
`, profile)
		for _, finding := range report.Findings {
			if strings.HasPrefix(finding.Code, "E_NUMBER") {
				t.Errorf("%s: %+v", profile, finding)
			}
		}
	}
}
