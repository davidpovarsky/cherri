package shortcutcompare

import "testing"

func TestOneGraphEnvelope(t *testing.T) {
	a := map[string]any{"WFWorkflowClientVersion": "1", "WFWorkflowActions": []any{}}
	b := map[string]any{"WFWorkflowClientVersion": "2", "WFWorkflowActions": []any{}, "WFWorkflowTriggers": []any{}}
	if !CompareOneGraph(a, b).Equal || a["WFWorkflowClientVersion"] != "1" {
		t.Fatal("client and omitted empty header")
	}
	for _, value := range []any{false, "x", 0, []any{"x"}} {
		b["WFWorkflowTriggers"] = value
		if CompareOneGraph(a, b).Equal {
			t.Fatal(value)
		}
	}
	delete(b, "WFWorkflowTriggers")
	action := func(id string) any { return map[string]any{"WFWorkflowActionIdentifier": "is.workflow.actions." + id} }
	a["WFWorkflowActions"] = []any{action("showresult")}
	b["WFWorkflowActions"] = []any{action("showresult"), action("nothing")}
	if CompareOneGraph(a, b).Equal {
		t.Fatal("lost action")
	}
	b["WFWorkflowActions"] = []any{action("showresult")}
	b["WFWorkflowActions"].([]any)[0].(map[string]any)["WFWorkflowActionParameters"] = map[string]any{}
	if CompareOneGraph(a, b).Equal {
		t.Fatal("ignored nested empty field")
	}
}
