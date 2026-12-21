package service

import (
	"strings"
	"testing"
)

func TestP15ModuleServicesBuiltinSignaturePreserved(t *testing.T) {
	code, line, column := p15EditorCursor(t, "import \"web\" as net\nnet.addToReadingList(|)")
	svc := NewService(nil)
	svc.OpenDocument("file:///module-builtin-compat.cherri", 1, code)
	got := svc.SignatureHelp("file:///module-builtin-compat.cherri", line, column)
	if got == nil || !strings.Contains(got.Label, "addToReadingList(") || len(got.Parameters) == 0 {
		t.Fatalf("existing canonical imported action signature disappeared: %+v", got)
	}
}
