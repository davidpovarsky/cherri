package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/migrate"
	"howett.net/plist"
)

func inlineIfActions(t *testing.T, source string) (identifiers []string) {
	t.Helper()
	var response = compileForMobileMode(source, "Inline", "v2", false)
	if !response.OK {
		t.Fatalf("%s\n%s", response.Error, source)
	}
	var data, err = base64.StdEncoding.DecodeString(response.PlistBase64)
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct{ WFWorkflowActions []map[string]any }
	if _, err = plist.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	for _, action := range workflow.WFWorkflowActions {
		identifiers = append(identifiers, strings.TrimPrefix(action["WFWorkflowActionIdentifier"].(string), "is.workflow.actions."))
	}
	return identifiers
}

// A ternary has to be the same as the if expression it is short for.
func TestInlineIfIsAnIfExpression(t *testing.T) {
	for short, long := range map[string]string{
		`show(n > 5 ? "big" : "small")`:               `show(if n > 5 { yield "big" } else { yield "small" })`,
		`let r: Number = n > 2 && n < 9 ? n + 1 : 0`:  `let r: Number = if n > 2 && n < 9 { yield n + 1 } else { yield 0 }`,
		`repeat n > 2 ? 4 : 1 { show("again") }`:      `repeat (if n > 2 { yield 4 } else { yield 1 }) { show("again") }`,
		`show(n == 1 ? "one" : n == 2 ? "two" : "x")`: `show(if n == 1 { yield "one" } else { yield if n == 2 { yield "two" } else { yield "x" } })`,
	} {
		var got, want = inlineIfActions(t, "let n = 6\n"+short), inlineIfActions(t, "let n = 6\n"+long)
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: %v, want %v", short, got, want)
		}
	}
}

// The value of ?? is checked and output, and an action must not run again for the second.
func TestCoalesceRunsItsValueOnce(t *testing.T) {
	for _, source := range []string{
		`show(getClipboard() ?? "none")`,
		`show((getClipboard() ?? "none") ?? "last")`,
		`let c = getClipboard() ?? 5
show(c)`,
		`var x: Text? = none
show(x ?? getClipboard() ?? "last")`,
	} {
		var count int
		for _, identifier := range inlineIfActions(t, source) {
			if identifier == "getclipboard" {
				count++
			}
		}
		if count != 1 {
			t.Errorf("the clipboard is read %d times by\n%s", count, source)
		}
	}
}

func TestCoalesceTypes(t *testing.T) {
	for source, valid := range map[string]bool{
		`function pick(v: Text?) -> Text { return v ?? "none" }
show(pick(v: none))`: true,
		`let n = 3
let r = (n ?? 2) + 5`: true,
		`var a: Text? = none
var b: Text? = "x"
let c: Text? = a ?? b
show(c ?? "last")`: true,
		`function pick(a: Text?, b: Text?) -> Text { return a ?? b }`: false,
		`var a: Text? = none
let c: Text = a ?? 5`: false,
		`let c = missing ?? 5`: false,
	} {
		var response = compileForMobileMode(source, "Inline", "v2", false)
		if response.OK != valid {
			t.Errorf("compiles: %t, want %t: %s\n%s", response.OK, valid, response.Error, source)
		}
		if strings.Count(response.Error, `"missing"`) > 1 {
			t.Errorf("the value is reported twice: %s", response.Error)
		}
	}
}

// The official compiler has the same two operators, so its source has to keep working when it is migrated.
func TestInlineIfOfOfficialSourceMigrates(t *testing.T) {
	var v2, diagnostics, err = migrate.MigrateSourceWithDiagnostics(`@n = 7
const name = "cherri"
const label = @n > 5 && @n < 9 ? "in" : "out"
const kept = name ?? "default"
@total = 0
repeat i for @n > 5 ? 2 : 1 { @total += 1
}
show("{label} {kept} {@total}")
`)
	if err != nil {
		t.Fatal(err, diagnostics)
	}
	var identifiers = inlineIfActions(t, v2)
	if count := strings.Count(strings.Join(identifiers, " "), "conditional"); count != 9 {
		t.Errorf("%d If actions, want three for each operator: %v", count, identifiers)
	}
}
