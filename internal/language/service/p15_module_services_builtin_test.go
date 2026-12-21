package service

import (
	"strings"
	"testing"
)

func TestP15ModuleServicesBuiltinBoundNamespace(t *testing.T) {
	for _, shadow := range []string{"", "function addToReadingList(value: Number) -> Number { return value }\n"} {
		t.Run(shadow, func(t *testing.T) {
			code, line, column := p15EditorCursor(t, "import \"web\" as net\n"+shadow+"net.addToReadingList(|)")
			svc := NewService(nil)
			const uri = "file:///module-canonical-namespace.cherri"
			svc.OpenDocument(uri, 1, code)
			got := svc.SignatureHelp(uri, line, column)
			if got == nil || !strings.HasPrefix(got.Label, "net.addToReadingList(") || strings.HasPrefix(got.Label, "function ") {
				t.Fatalf("bound canonical action borrowed a same-spelled local/global function: %+v", got)
			}
			complete, line, col := p15EditorCursor(t, "import \"web\" as net\nnet.|")
			svc.ChangeDocument(uri, 2, complete)
			found := false
			for _, item := range svc.Complete(uri, line, col) {
				found = found || item.Label == "net.addToReadingList"
			}
			if !found {
				t.Fatal("original builtin-action completion dispatch disappeared")
			}
		})
	}
}

func TestP15ModuleServicesBuiltinUnknownExport(t *testing.T) {
	code, line, column := p15EditorCursor(t, "import \"web\" as net\nnet.round(1|)")
	svc := NewService(nil)
	const uri = "file:///module-canonical-unknown.cherri"
	svc.OpenDocument(uri, 1, code)
	if got := svc.SignatureHelp(uri, line, column); got != nil {
		t.Fatalf("builtin module borrowed foreign canonical schema: %+v", got)
	}
}
