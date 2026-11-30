package service

import (
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/analysis"
	"github.com/electrikmilk/cherri/internal/language/schema"
)

func TestNativeTriggerInputAnalysisAndCompletion(t *testing.T) {
	var svc = NewService(schema.DefaultRegistry())
	var uri = "file:///trigger-input.cherri"
	svc.OpenDocument(uri, 1, "let event = NotificationInput\ngetType(event)\n")
	var diags, _ = svc.Analyze(uri)
	for _, diag := range diags {
		if diag.Severity == analysis.SeverityError {
			t.Fatalf("notification input is not recognized: %v", diag)
		}
	}
	var found bool
	for _, item := range svc.Complete(uri, 3, 1) {
		if item.Label == "NotificationInput" {
			found = item.Kind == CompletionKindVariable && strings.Contains(item.Detail, "AnyContent")
		}
	}
	if !found {
		t.Fatal("editor must expose the same AnyContent trigger input as the analyzer")
	}
	for i, source := range []string{
		"NotificationInput = \"immutable\"\n",
		"getType(notificationInput)\n",
	} {
		svc.OpenDocument(uri, i+2, source)
		diags, _ = svc.Analyze(uri)
		var failed bool
		for _, diag := range diags {
			failed = failed || diag.Severity == analysis.SeverityError
		}
		if !failed {
			t.Fatalf("invalid global input reference accepted: %s", source)
		}
	}
}
