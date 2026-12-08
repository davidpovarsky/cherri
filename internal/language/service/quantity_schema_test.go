package service

import (
	"strings"
	"testing"
)

func TestQuantityEditorSignatures(t *testing.T) {
	var cases = []struct{ action, parameter string }{
		{"adjustDate", "unit"},
		{"findPlaces", "radius"},
		{"makeSizedDiskImage", "diskSize"},
		{"seek", "timeInterval"},
		{"setAudiobookSleepTimer", "duration"},
		{"startTimer", "duration"},
	}
	for _, tc := range cases {
		t.Run(tc.action, func(t *testing.T) {
			var svc = NewService(nil)
			var uri = "file:///quantity-signature-" + tc.action + ".cherri"
			svc.OpenDocument(uri, 1, tc.action+"()")
			var hover = svc.Hover(uri, 1, 2)
			if hover == nil || !strings.Contains(hover.Contents, "- `"+tc.parameter+"`: `Quantity`") {
				t.Fatalf("hover lost the canonical quantity type: %#v", hover)
			}
			var signature = svc.SignatureHelp(uri, 1, len(tc.action)+2)
			if signature == nil || !strings.Contains(signature.Label, tc.parameter+"?: Quantity") {
				t.Fatalf("signature help lost the canonical quantity type: %#v", signature)
			}
		})
	}
}
