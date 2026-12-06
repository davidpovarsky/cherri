package lsp

import (
	"encoding/json"
	"strings"
	"testing"
)

const finalEnumMemberRenameMethod = "cherri/renameEnumMember"

func TestFinalLSPEnumMemberRenameActualProtocol(t *testing.T) {
	for _, tc := range []struct {
		name, source, expected string
		firstText              string
	}{
		{"explicit", "enum Mode{Ready=\"wire\"}\nlet a=Mode.Ready\n",
			"enum Mode{Available=\"wire\"}\nlet a=Mode.Available\n", "Available"},
		{"implicit_unicode", "// 😀 שלום\r\nenum מצב{מוכן}\r\nlet a=מצב.מוכן\r\n",
			"// 😀 שלום\r\nenum מצב{זמין=\"מוכן\"}\r\nlet a=מצב.זמין\r\n", "זמין=\"מוכן\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldName, newName := "Ready", "Available"
			if tc.name == "implicit_unicode" {
				oldName, newName = "מוכן", "זמין"
			}
			const uri = "file:///enum-member-lsp.cherri"
			params := nextTypeRenameLSPParams(uri, 9, tc.source, strings.LastIndex(tc.source, oldName)+len(oldName), newName)
			messages := nextTypeRenameLSPExchange(t,
				nextTypeRenameLSPOpen(uri, 9, tc.source),
				p15Request("rename", finalEnumMemberRenameMethod, params),
				p15Request("repeat", finalEnumMemberRenameMethod, params))
			var results []map[string]any
			for _, message := range messages {
				if message["method"] == "workspace/applyEdit" {
					t.Fatal("rename mutated client workspace")
				}
				if message["id"] == "rename" || message["id"] == "repeat" {
					if message["error"] != nil {
						t.Fatal(message)
					}
					results = append(results, p15Object(t, message["result"]))
				}
			}
			if len(results) != 2 {
				t.Fatal("missing real protocol response", messages)
			}
			for _, result := range results {
				if len(result) != 2 {
					t.Fatal("non-versioned result", result)
				}
				document := p15Object(t, result["textDocument"])
				if document["uri"] != uri || document["version"] != float64(9) || len(document) != 2 {
					t.Fatal("foreign document/version", document)
				}
				edits := p15Array(t, result["edits"])
				if len(edits) != 2 {
					t.Fatal("wrong edit count", edits)
				}
				updated := tc.source
				lastStart := len(tc.source) + 1
				for i := len(edits) - 1; i >= 0; i-- {
					edit := p15Object(t, edits[i])
					rng := p15Object(t, edit["range"])
					start, err := p15E06ByteOffset(tc.source, rng["start"])
					if err != nil {
						t.Fatal(err)
					}
					end, err := p15E06ByteOffset(tc.source, rng["end"])
					if err != nil || end < start || end > lastStart || tc.source[start:end] != oldName {
						t.Fatal("unbound original UTF-16 edit", edit, err)
					}
					want := newName
					if i == 0 {
						want = tc.firstText
					}
					if edit["newText"] != want {
						t.Fatal("original heterogeneous splice lost", edit, want)
					}
					updated = updated[:start] + want + updated[end:]
					lastStart = start
				}
				if updated != tc.expected {
					t.Fatalf("full source changed incorrectly: %q want %q", updated, tc.expected)
				}
			}
			left, _ := json.Marshal(results[0])
			right, _ := json.Marshal(results[1])
			if string(left) != string(right) {
				t.Fatal("first proposal silently mutated server document")
			}
		})
	}
}

func TestFinalLSPEnumMemberRenameRefusals(t *testing.T) {
	const uri = "file:///enum-member-lsp-refusal.cherri"
	const text = "// 😀\nenum Mode{Ready,Done}\nlet a=Mode.Ready\n"
	for _, scenario := range []string{"missing_version", "stale_version", "split_surrogate", "collision", "closed"} {
		t.Run(scenario, func(t *testing.T) {
			params := nextTypeRenameLSPParams(uri, 3, text, strings.LastIndex(text, "Ready")+1, "Available")
			expectedCode := -32803
			before := []map[string]any{nextTypeRenameLSPOpen(uri, 3, text)}
			switch scenario {
			case "missing_version":
				delete(params["textDocument"].(map[string]any), "version")
				expectedCode = -32602
			case "stale_version":
				params["textDocument"].(map[string]any)["version"] = 2
			case "split_surrogate":
				params["position"] = map[string]any{"line": 0, "character": 4}
				expectedCode = -32602
			case "collision":
				params["newName"] = "Done"
			case "closed":
				before = append(before, nextTypeRenameLSPClose(uri))
				expectedCode = -32602
			}
			before = append(before, p15Request("refused", finalEnumMemberRenameMethod, params))
			nextTypeRenameLSPError(t, nextTypeRenameLSPExchange(t, before...), "refused", expectedCode)
		})
	}
}
