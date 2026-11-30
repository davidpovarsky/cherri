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

func TestNativeTriggerInputCompletionContext(t *testing.T) {
	var cases = []struct {
		name   string
		source string
		want   []string
	}{
		{"ordinary_broad_input", "let value = 7\nnumber(|)", nil},
		{"declared_notification", "trigger notification(apps: [\"org.cherrilang.qa.Receiver\"])\nnumber(|)", []string{"NotificationInput"}},
		{"case_insensitive_family", "trigger NOTIFICATION(apps: [\"org.cherrilang.qa.Receiver\"])\nnumber(|)", []string{"NotificationInput"}},
		{"shortcut_declared_family", "shortcut \"Event\" { trigger screenshot }\nnumber(|)", []string{"ScreenshotInput"}},
		{"family_without_event_input", "trigger charging(event: .connect)\nnumber(|)", nil},
		{"referenced_external_automation", "let event = NotificationInput\nnumber(|)", []string{"NotificationInput"}},
		{"explicit_identifier_prefix", "let event = Noti|", []string{"NotificationInput"}},
		{"member_prefix_is_not_global", "native.Noti|", nil},
		{"quoted_and_commented_names", "let label = \"NotificationInput\"\n// EmailInput\nnumber(|)", nil},
		{"shadowed_parameter", "function f(NotificationInput: Text) -> Text { return NotificationInput }\nnumber(|)", nil},
		{"active_family_shadow_uses_local_type", "trigger notification(apps: [\"org.cherrilang.qa.Receiver\"])\nfunction needText(value: Text) -> Text { return value }\nfunction f(NotificationInput: Number) -> Text { return needText(|) }", nil},
		{"typed_parameter_still_filters", "trigger notification(apps: [\"org.cherrilang.qa.Receiver\"])\nfunction needNumber(value: Number) -> Number { return value }\nneedNumber(|)", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var svc = NewService(schema.DefaultRegistry())
			var uri = "file:///trigger-completion-context.cherri"
			code, line, column := p15EditorCursor(t, tc.source)
			svc.OpenDocument(uri, 1, code)
			var actual []CompletionItem
			for _, item := range svc.Complete(uri, line, column) {
				if _, native := schema.LookupNativeTriggerInput(item.Label); native {
					actual = append(actual, item)
				}
			}
			if err := p15E01VariableSetError(actual, tc.want); err != nil {
				t.Fatal(err)
			}
		})
	}
}
