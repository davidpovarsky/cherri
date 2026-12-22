package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/electrikmilk/cherri/internal/language/backend"
	"github.com/electrikmilk/cherri/internal/language/source"
	"github.com/electrikmilk/cherri/internal/language/syntax"
)

func navigationSyntheticSession(t *testing.T) (*CanonicalBackendSession, string) {
	t.Helper()
	content := "// שלום 🍒\nfunction helper() -> Void { getClipboard() }\nhelper()\n"
	parser := syntax.NewParser(source.NewFile("Fixture.cherri", "Fixture.cherri", 1, content))
	program := parser.ParseProgram()
	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}
	function := program.Declarations[0].(*syntax.FunctionDecl)
	call := function.Body.Statements[0].(*syntax.ExprStmt).Expr.(*syntax.CallExpr)
	session := &CanonicalBackendSession{previewNavigationEnabled: true}
	session.BeginFunctionNavigationPrefix()
	session.shortcut.WFWorkflowActions = []ShortcutAction{
		{WFWorkflowActionIdentifier: "is.workflow.actions.gettext", WFWorkflowActionParameters: map[string]any{"WFTextActionText": "0"}},
		{WFWorkflowActionIdentifier: "is.workflow.actions.setvariable", WFWorkflowActionParameters: map[string]any{"WFVariableName": "_cherri_is_fn"}},
	}
	session.BeginFunctionNavigationBody(backend.FunctionNavigationOrigin{
		CallSpan: call.Span, FunctionName: function.Name, DeclarationSpan: function.Span,
	})
	parameters := map[string]any{"UUID": "TARGET"}
	session.shortcut.WFWorkflowActions = append(session.shortcut.WFWorkflowActions,
		ShortcutAction{WFWorkflowActionIdentifier: "is.workflow.actions.getclipboard", WFWorkflowActionParameters: parameters})
	session.rememberPreviewNavigationCall(backend.ResolvedCall{VisualSourceOrigin: &backend.VisualSourceOrigin{CallSpan: call.Span}},
		parameters, "is.workflow.actions.getclipboard")
	session.EndFunctionNavigationBody()
	return session, content
}

func TestPreviewNavigationRejectsChangedPrefix(t *testing.T) {
	mutations := []struct {
		name   string
		change func(*CanonicalBackendSession, string)
	}{
		{"prefix_value", func(s *CanonicalBackendSession, _ string) {
			s.shortcut.WFWorkflowActions[0].WFWorkflowActionParameters["WFTextActionText"] = "changed"
		}},
		{"prefix_clone", func(s *CanonicalBackendSession, _ string) {
			s.shortcut.WFWorkflowActions[0].WFWorkflowActionParameters = map[string]any{"WFTextActionText": "0"}
		}},
		{"prefix_reordered", func(s *CanonicalBackendSession, _ string) { a := s.shortcut.WFWorkflowActions; a[0], a[1] = a[1], a[0] }},
		{"prefix_inserted", func(s *CanonicalBackendSession, _ string) {
			s.shortcut.WFWorkflowActions = append([]ShortcutAction{{WFWorkflowActionIdentifier: "is.workflow.actions.nothing", WFWorkflowActionParameters: map[string]any{}}}, s.shortcut.WFWorkflowActions...)
		}},
		{"duplicate_prefix_identity", func(s *CanonicalBackendSession, _ string) {
			s.shortcut.WFWorkflowActions = append(s.shortcut.WFWorkflowActions, s.shortcut.WFWorkflowActions[0])
		}},
		{"target_moved", func(s *CanonicalBackendSession, _ string) {
			s.shortcut.WFWorkflowActions = append(s.shortcut.WFWorkflowActions[:2], s.shortcut.WFWorkflowActions[1], s.shortcut.WFWorkflowActions[2])
		}},
		{"target_identifier", func(s *CanonicalBackendSession, _ string) {
			s.shortcut.WFWorkflowActions[2].WFWorkflowActionIdentifier = "is.workflow.actions.delay"
		}},
		{"duplicate_target_identity", func(s *CanonicalBackendSession, _ string) {
			s.shortcut.WFWorkflowActions = append(s.shortcut.WFWorkflowActions, s.shortcut.WFWorkflowActions[2])
		}},
		{"raw_workflow", func(s *CanonicalBackendSession, _ string) { s.hasRawWorkflow = true }},
		{"unfinished", func(s *CanonicalBackendSession, _ string) { s.previewNavigation.complete = false }},
		{"foreign_source", func(s *CanonicalBackendSession, _ string) {
			s.previewNavigation.origin.CallSpan.Document = "Imported.cherri"
		}},
		{"unicode_middle", func(s *CanonicalBackendSession, source string) {
			s.previewNavigation.origin.CallSpan.Start.ByteOffset = strings.Index(source, "🍒") + 1
		}},
	}
	baseline, source := navigationSyntheticSession(t)
	if baseline.finalizePreviewNavigationAction("Fixture.cherri", source) == nil {
		t.Fatal("unchanged explicit boundary was rejected")
	}
	for _, mutation := range mutations {
		t.Run(mutation.name, func(t *testing.T) {
			session, source := navigationSyntheticSession(t)
			mutation.change(session, source)
			if session.finalizePreviewNavigationAction("Fixture.cherri", source) != nil {
				t.Fatal("changed prefix/source acquired an initial anchor")
			}
		})
	}
}

func TestPreviewNavigationCapabilityAndFailedBuild(t *testing.T) {
	for _, mode := range []string{"v2", "legacy", "upstream-2.4", "upstream-3.0", "auto", ""} {
		if err := validatePreviewNavigationRequest(0, 1, mode); err != nil {
			t.Fatal("omitted capability changed original request validation", mode, err)
		}
		if mode != "v2" && validatePreviewNavigationRequest(1, 3, mode) == nil {
			t.Fatal("navigation accepted unsupported mode", mode)
		}
	}
	for _, versions := range [][2]int{{-1, 3}, {2, 3}, {1, 1}, {1, 2}} {
		if validatePreviewNavigationRequest(versions[0], versions[1], "v2") == nil {
			t.Fatal("unsupported navigation/source versions accepted")
		}
	}
	result, encoded := navigationRequest(t, "function broken(", 1)
	if result.OK || encoded["previewNavigationMap"] != nil {
		t.Fatal("failed compilation published navigation")
	}
}

func TestPreviewNavigationIntegrityVectors(t *testing.T) {
	raw, err := os.ReadFile("docs/language-v2/preview-navigation-v1/integrity-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct {
		Name    string               `json:"name"`
		Mapping previewNavigationMap `json:"mapping"`
		SHA256  string               `json:"sha256"`
	}
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 3 {
		t.Fatal("missing cross-language codec vectors")
	}
	for _, vector := range vectors {
		if got := previewNavigationIntegrity(vector.Mapping); got != vector.SHA256 {
			t.Fatalf("%s integrity=%s want=%s", vector.Name, got, vector.SHA256)
		}
		changed := vector.Mapping
		changed.ActionCount++
		if previewNavigationIntegrity(changed) == vector.SHA256 {
			t.Fatal("action count mutation did not change integrity")
		}
	}
}
