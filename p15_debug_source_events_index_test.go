package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestP15DebugSourceEventsKeepActualPreviewIndexAndEdit(t *testing.T) {
	const source = "let flag = true\ndebugLog()\ndebugExport()\n// Preserve שלום 🍒\nwait(2) // target\n"
	var response mobileCompileResponse
	actions := rp41MobilePreviewActions(t, source, &response)
	events, err := p15CheckSourceEventGraph(actions)
	if err != nil || len(events) != 1 {
		t.Fatalf("real source-event expansion missing: %v %d", err, len(events))
	}
	wait, ok := schema.DefaultRegistry().LookupAction("wait")
	if !ok {
		t.Fatal("canonical Wait missing")
	}
	parameter, ok := wait.PrimaryParameter()
	if !ok {
		t.Fatal("canonical Wait input missing")
	}
	baseline := rp41MobilePreviewActions(t, "wait(2)\n")
	var value any
	for _, action := range baseline {
		if action.WFWorkflowActionIdentifier == wait.AppleIdentifier {
			value = action.WFWorkflowActionParameters[parameter.WireKey]
		}
	}
	index := rp41NativeLiteralIndex(t, actions, wait.AppleIdentifier, parameter.WireKey, value)
	if index <= 4 {
		t.Fatal("fixture did not cross actual finalized event/export expansion")
	}
	updated, err := rp41ApplyPreviewEdit(t, source, response, index, parameter.WireKey, "9")
	if err != nil {
		t.Fatal(err)
	}
	if updated != strings.Replace(source, "wait(2)", "wait(9)", 1) {
		t.Fatal("finalized native index edited another source range")
	}
	rebuilt := rp41MobilePreviewActions(t, updated)
	if len(rebuilt) != len(actions) {
		t.Fatal("literal preview edit changed expansion cardinality")
	}
	if events, err = p15CheckSourceEventGraph(rebuilt); err != nil || len(events) != 1 {
		t.Fatalf("preview rebuild broke source-event graph: %v", err)
	}
}

func TestP15DebugSourceEventsKeepOpaqueNativeParameters(t *testing.T) {
	const source = "let flag = true\ndebugLog()\ndebugExport()\n" +
		"native.action(\"com.example.p15.source-events.opaque\", {\"UUID\":\"DEADBEEF-0000-4000-8000-000000000001\",\"opaque\":\"verbatim source\"})\nreturn 1\n"
	actions, events := p15SourceEventActions(t, source, false)
	if len(events) != 1 {
		t.Fatal("fixture has no enrolled source event")
	}
	found := 0
	for _, action := range actions {
		if action.WFWorkflowActionIdentifier != "com.example.p15.source-events.opaque" {
			continue
		}
		found++
		if !reflect.DeepEqual(action.WFWorkflowActionParameters, map[string]any{
			"UUID": "DEADBEEF-0000-4000-8000-000000000001", "opaque": "verbatim source",
		}) {
			t.Fatalf("opaque native parameters changed: %#v", action.WFWorkflowActionParameters)
		}
	}
	if found != 1 {
		t.Fatalf("opaque native action count %d", found)
	}
}
