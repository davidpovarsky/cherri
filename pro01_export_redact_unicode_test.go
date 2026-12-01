package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// These checks validate the emitted literal alternatives and ordinary regex
// controls. Apple Match Text execution is a separate native acceptance gate.
func TestPRO01DebugExportUnicodeRedaction(t *testing.T) {
	const lowerFirst = `["i", "İ", "i", "סוד", "a|b", "a.b"]`
	fixture, err := os.ReadFile("tests/pro01-debug-export-redact-unicode.cherri")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(fixture), lowerFirst) != 1 {
		t.Fatal("fixture must contain exactly one authored redactKeys list")
	}
	for _, tc := range []struct {
		name string
		list string
		keys []string
	}{
		{"lower_first", lowerFirst, []string{"i", "İ", "i", "סוד", "a|b", "a.b"}},
		{"dotted_first", `["İ", "i", "İ", "סוד", "a|b", "a.b"]`, []string{"İ", "i", "İ", "סוד", "a|b", "a.b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("options", func(t *testing.T) {
				keys, err := parseDebugExportRedactKeys(tc.keys)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("authored keys=%q; retained keys=%q", tc.keys, keys)
				for _, key := range tc.keys {
					count := 0
					for _, retained := range keys {
						if retained == key {
							count++
						}
					}
					if count != 1 {
						t.Errorf("explicit literal %q (%U) retained %d times; want once", key, []rune(key), count)
					}
				}
			})
			source := strings.Replace(string(fixture), lowerFirst, tc.list, 1)
			for _, legacy := range []bool{false, true} {
				name := "v2"
				if legacy {
					name = "legacy"
				}
				t.Run(name, func(t *testing.T) {
					actions := compileDebugFixture(t, derivedUUIDSource(t, source, legacy), legacy)
					var patterns []string
					for _, action := range actions {
						if action.WFWorkflowActionIdentifier != "is.workflow.actions.text.match" {
							continue
						}
						p := action.WFWorkflowActionParameters
						pattern, ok := p["WFMatchTextPattern"].(string)
						if ok && strings.HasPrefix(pattern, "^(?:authorization|") {
							if p["WFMatchTextCaseSensitive"] != false {
								t.Fatal("selective redaction lost native case-insensitive matching")
							}
							patterns = append(patterns, pattern)
						}
					}
					if len(patterns) != 1 {
						t.Fatalf("got %d sensitive-key patterns; want one", len(patterns))
					}
					t.Logf("emitted pattern=%q", patterns[0])
					matcher, err := regexp.Compile("(?i)" + patterns[0])
					if err != nil {
						t.Fatal(err)
					}
					for _, key := range []string{"i", "I", "İ", "סוד", "a|b", "a.b", "authorization", "AUTHORIZATION"} {
						if !matcher.MatchString(key) {
							t.Errorf("explicit/protected key %q (%U) escapes emitted redaction pattern", key, []rune(key))
						}
					}
					for _, key := range []string{"public", "a", "b", "axb", "prefixi", "isuffix", "othera|b", "סודי"} {
						if matcher.MatchString(key) {
							t.Errorf("unrelated key %q matched; literal quoting or boundaries changed", key)
						}
					}
				})
			}
		})
	}
	t.Run("control_characters", func(t *testing.T) {
		for _, key := range []string{"i\n", "İ\x00"} {
			if _, err := parseDebugExportRedactKeys([]string{key}); err == nil {
				t.Errorf("control-containing redactKeys literal %q was accepted", key)
			}
		}
	})
}
