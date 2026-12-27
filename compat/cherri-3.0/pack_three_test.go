package main

import (
	"fmt"
	"strings"
	"testing"
)

// M3-019, M3-028: source annotations alone do not type these inputs.
func TestPackThreeInputClasses(t *testing.T) {
	actions := compiledActions(t, `@d = {"k":"2020-01-01"}
@x: date
@x = getValue(@d, "k")
if @x > CurrentDate {show("after")}
if @x isToday {show("today")}
@y: text
@y = ShortcutInput
if @y == "4" {show("text")}
`)
	var seen []string
	for _, a := range actions {
		p, _ := a["WFWorkflowActionParameters"].(map[string]any)
		if p["WFCondition"] == nil {
			continue
		}
		code := fmt.Sprint(p["WFCondition"])
		class := "WFDateContentItem"
		if code == "4" {
			class = "WFStringContentItem"
		}
		if (code == "2") != (p["WFDate"] != nil) || strings.Count(fmt.Sprint(p["WFInput"]), class) != 1 {
			t.Errorf("%s input missing or duplicated: %v", class, p)
		}
		seen = append(seen, code)
	}
	if strings.Join(seen, ",") != "2,1002,4" {
		t.Fatal(seen)
	}
}
