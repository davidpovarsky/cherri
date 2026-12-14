//go:build ios || cherri24

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"strings"
	"testing"

	"howett.net/plist"
)

func TestOfficial24MobileIsolation(t *testing.T) {
	const mode = "upstream-2.4"
	const valid = "@name = \"hello\"\nshow(@name)\n"
	doc := mobileDocumentContext{URI: "file:///tmp/input.cherri", DocumentID: "e394ecbf-a083-48dc-9435-e13b0fe63b7c", Revision: 7, AssetRevision: 3}
	for _, tc := range []struct {
		name, source, reason string
		sign                 bool
	}{
		{"official", valid, "", false},
		{"nonfatal warning", "stop()\nshow(\"unreachable\")\n", "", false},
		{"syntax", "show(\n", "Value expected", false},
		{"local file", "#include 'input.cherri'\n", "Local includes", false},
		{"sign", valid, "unsigned", true},
		{"limit", strings.Repeat(" ", 1<<20+1), "exceeds", false},
		{"fresh declarations after errors", valid, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := compileForMobileDocumentWithOptions(tc.source, "Document", mode, tc.sign, CompileOptions{}, &doc)
			if r.Mode != mode || r.Document == nil || *r.Document != doc || r.SignedBase64 != "" || r.PreviewSourceMap != nil || r.SourceSymbols != nil {
				t.Fatal("unexpected document, mode, or native metadata")
			}
			if tc.reason != "" {
				if r.OK || !strings.Contains(r.Error, tc.reason) || r.PlistBase64 != "" {
					t.Fatalf("expected %q, got %q", tc.reason, r.Error)
				}
				return
			}
			if !r.OK {
				t.Fatal(r.Error)
			}
			data, err := base64.StdEncoding.DecodeString(r.PlistBase64)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(data, []byte(xml.Header)) {
				t.Fatal("Shortcut output contains text before its XML declaration")
			}
			var result struct {
				WFWorkflowActions []struct{ WFWorkflowActionIdentifier string }
			}
			if _, err = plist.Unmarshal(data, &result); err != nil {
				t.Fatal(err)
			}
			actions := result.WFWorkflowActions
			if len(actions) == 0 || actions[len(actions)-1].WFWorkflowActionIdentifier != "is.workflow.actions.showresult" {
				t.Fatalf("unexpected actions: %v", actions)
			}
		})
	}
	if r := compileForMobile("show(\"V2\")\n", "V2", false); !r.OK || r.Mode != "v2" {
		t.Fatalf("V2 regression: %s", r.Error)
	}
}
