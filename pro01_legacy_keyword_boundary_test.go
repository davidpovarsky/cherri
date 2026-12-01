package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"unicode/utf8"
)

// The original Actions adapter reproduction compiled successfully but silently
// erased a standalone action-prefixed call. Check the complete native action,
// not merely a successful compiler exit or a renamed-source workaround.
func TestPRO01LegacyKeywordPrefixedCalls(t *testing.T) {
	const nativeID = "com.sindresorhus.Actions.IsLocationServicesEnabledIntent"
	const descriptor = "{\"AppIntentDescriptor\":{\"TeamIdentifier\":\"YG56YK5RN5\",\"BundleIdentifier\":\"com.sindresorhus.Actions\",\"Name\":\"Actions\",\"AppIntentIdentifier\":\"IsLocationServicesEnabledIntent\",\"ActionRequiresAppInstallation\":true}}"
	wantParams := map[string]any{
		"AppIntentDescriptor": map[string]any{
			"TeamIdentifier":                "YG56YK5RN5",
			"BundleIdentifier":              "com.sindresorhus.Actions",
			"Name":                          "Actions",
			"AppIntentIdentifier":           "IsLocationServicesEnabledIntent",
			"ActionRequiresAppInstallation": true,
		},
	}
	for _, name := range []string{
		"actionsAppIsLocationServicesEnabled",
		"action1", "action_1", "actionשלום",
		"enumResult", "functionResult", "copyResult", "pasteResult",
		"constResult", "ifResult", "menuResult", "itemResult",
	} {
		t.Run(name, func(t *testing.T) {
			r := newRoundTripRunner(t)
			source := fmt.Sprintf("action '%s' %s(): variable %s\n\n%s()\n", nativeID, name, descriptor, name)
			path := filepath.Join(r.dir, name+".cherri")
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			r.runCherri(name, path, "--legacy", "--skip-sign", "--no-ansi")
			output := filepath.Join(r.dir, name+"_unsigned.shortcut")
			doc := loadRoundTripDocument(t, output)
			raw, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("PRO01_KEYWORD_UNSIGNED_BASE64: %s", base64.StdEncoding.EncodeToString(raw))
			actions, ok := doc["WFWorkflowActions"].([]any)
			if !ok || len(actions) != 1 {
				t.Fatalf("standalone %s call emitted %T / %d actions; want exactly one", name, doc["WFWorkflowActions"], len(actions))
			}
			action, ok := actions[0].(map[string]any)
			if !ok || action["WFWorkflowActionIdentifier"] != nativeID || !reflect.DeepEqual(action["WFWorkflowActionParameters"], wantParams) {
				t.Fatalf("standalone call changed its exact native descriptor: %#v", actions)
			}
		})
	}
}

// Whole-word recognition must fail without consuming any cursor state. Tokens
// with a structural terminator retain their existing prefix behavior.
func TestPRO01LegacyKeywordLookaheadBoundaries(t *testing.T) {
	savedChars, savedChar, savedIdx := chars, char, idx
	savedLine, savedColumn := lineIdx, lineCharIdx
	t.Cleanup(func() {
		chars, char, idx = savedChars, savedChar, savedIdx
		lineIdx, lineCharIdx = savedLine, savedColumn
	})
	for _, tc := range []struct {
		name  string
		token tokenType
		input string
		match bool
	}{
		{"whole_word", Action, "action next", true},
		{"letter_suffix", Action, "actions()", false},
		{"digit_suffix", Action, "action1()", false},
		{"underscore_suffix", Action, "action_1()", false},
		{"hebrew_suffix", Action, "actionשלום()", false},
		{"directive_suffix", Definition, "#defineName", false},
		{"modifier_suffix", NonMac, "!macOnly", false},
		{"type_suffix", Integer, "numbered", false},
		{"repeat_delimiter", Repeat, "repeat item", true},
		{"for_delimiter", RepeatWithEach, "for entry", true},
		{"raw_ref_delimiter", RawRef, "rawRef(value)", true},
		{"raw_plist_delimiter", RawPlist, "rawPlist(value)", true},
		{"equality_operator", Is, "==number", true},
		{"inequality_operator", Not, "!=number", true},
		{"opening_brace", LeftBrace, "{text", true},
		{"empty_token", tokenType(""), "value", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chars, idx = []rune(tc.input), 0
			char, lineIdx, lineCharIdx = chars[0], 4, 7
			got := tokenAhead(tc.token)
			if got != tc.match {
				t.Fatalf("token %q in %q: got %v, want %v", tc.token, tc.input, got, tc.match)
			}
			if !tc.match {
				if idx != 0 || char != chars[0] || lineIdx != 4 || lineCharIdx != 7 {
					t.Fatalf("failed keyword match consumed cursor: idx=%d char=%q line=%d column=%d", idx, char, lineIdx, lineCharIdx)
				}
				return
			}
			if idx != utf8.RuneCountInString(string(tc.token)) {
				t.Fatalf("successful token match consumed wrong width: %d", idx)
			}
		})
	}
}
